// Package wonkka is the official client for the Wonkka API
// (https://wonkka.app/developers).
//
// This file is what the generated client (api.go) is built on: one request,
// sent again when it failed on the way, with the API's errors as a Go error;
// a walk over every page of a list; and the check of a webhook's signature. Only the standard library is used, so
// the module has no dependencies.
package wonkka

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	mathrand "math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Version is the version of this module, as the User-Agent sends it.
const Version = "1.4.0"

const (
	defaultBaseURL    = "https://api.wonkka.app/v1"
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 2
	// The longest the client waits because the API asked it to.
	longestWait = 60 * time.Second
)

// Client talks to the Wonkka API. Its resources (Products, Orders, ...) are
// its fields; it is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client

	Resources
}

// Option changes how a Client is built.
type Option func(*Client)

// WithBaseURL points the client at another address than
// https://api.wonkka.app/v1.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithHTTPClient sends the requests through the caller's own http.Client:
// its transport, proxy and redirects.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithTimeout bounds each attempt of a request, from sending it to reading
// its answer. It is 30 seconds unless set; zero or less leaves only the
// context's own deadline.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// WithMaxRetries sets how many times a request that got no answer, or one
// that failed on Wonkka's side, is sent again. It is 2 unless set; 0 never
// retries.
func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) { c.maxRetries = max(maxRetries, 0) }
}

// New returns a client that signs its requests with apiKey. A key that
// starts with wk_test_ talks to the sandbox.
func New(apiKey string, options ...Option) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(c)
	}
	c.Resources = newResources(c)
	return c
}

// String describes the client without its key, so printing one (with %v or
// %+v, in a log line) never shows it.
func (c *Client) String() string {
	return fmt.Sprintf("wonkka.Client{baseURL: %q, apiKey: [redacted]}", c.baseURL)
}

// GoString is String for %#v.
func (c *Client) GoString() string { return c.String() }

// insecure reports whether baseURL would carry the key in the clear: only
// https is used, except towards the machine itself.
func insecure(baseURL string) bool {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return true
	}
	switch parsed.Scheme {
	case "https":
		return false
	case "http":
		switch parsed.Hostname() {
		case "localhost", "127.0.0.1", "::1", "host.docker.internal":
			return false
		}
	}
	return true
}

// pathID is an id as one segment of a path. "." and ".." are refused: a URL
// reads them as "this folder" and "the one above", however they are encoded,
// so the request would reach another endpoint.
func pathID(id string) (string, error) {
	if id == "." || id == ".." {
		return "", fmt.Errorf("wonkka: %q is not an id", id)
	}
	return url.PathEscape(id), nil
}

// Issue is one field of a request the API could not accept.
type Issue struct {
	// Where it is in the body or the query: "items.0.quantity".
	Path    string `json:"path"`
	Message string `json:"message"`
}

// Error is a request the API refused. Branch on Code, which never changes;
// Message is for people. Reach it with errors.As:
//
//	var refused *wonkka.Error
//	if errors.As(err, &refused) && refused.Code == "order.cannot_move" {
//	}
type Error struct {
	Code    string
	Message string
	// The HTTP status of the answer.
	Status int
	// What to quote to support; empty when the answer carried none.
	RequestID string
	// What was wrong with each field, for a request.invalid.
	Issues []Issue
}

func (e *Error) Error() string {
	return fmt.Sprintf("wonkka: %s: %s", e.Code, e.Message)
}

// ConnectionError is a request that never got an answer: the connection
// failed, or the answer took longer than the timeout. Err is the cause.
// Reach it with errors.As:
//
//	var unreachable *wonkka.ConnectionError
//	if errors.As(err, &unreachable) {
//	}
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return "wonkka: the request got no answer: " + e.Err.Error()
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// do sends one request, again when it failed on the way, and decodes its
// answer into out. A status outside the 200s comes back as an *Error; no
// answer at all, as a *ConnectionError.
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	if insecure(c.baseURL) {
		return errors.New("wonkka: the base URL must use https (http is only for a local address)")
	}
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var encoded []byte
	if body != nil {
		var err error
		if encoded, err = json.Marshal(body); err != nil {
			return fmt.Errorf("wonkka: encoding the request: %w", err)
		}
	}
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+c.apiKey)
	headers.Set("User-Agent", "wonkka-go/"+Version)
	headers.Set("Accept", "application/json")
	if body != nil {
		headers.Set("Content-Type", "application/json")
	}
	// One key for every attempt of this call: a write that was applied but
	// whose answer was lost is answered again, never applied twice.
	if method != http.MethodGet {
		headers.Set("Idempotency-Key", newUUID())
	}

	for attempt := 0; ; attempt++ {
		response, text, err := c.send(ctx, method, target, headers, encoded)
		var failure error
		retryAfter := ""
		var unbuilt *notBuilt
		switch {
		case errors.As(err, &unbuilt):
			return fmt.Errorf("wonkka: %w", unbuilt.err)
		case err != nil:
			failure = &ConnectionError{Err: err}
			// The caller gave up, not the network: nothing to send again.
			if ctx.Err() != nil {
				return failure
			}
		case response.StatusCode >= 200 && response.StatusCode <= 299:
			if out == nil || len(bytes.TrimSpace(text)) == 0 {
				return nil
			}
			if err := json.Unmarshal(text, out); err != nil {
				return fmt.Errorf("wonkka: decoding the answer: %w", err)
			}
			return nil
		default:
			refused := refusal(response, text)
			if !retryable(refused) {
				return refused
			}
			failure = refused
			retryAfter = response.Header.Get("Retry-After")
		}
		if attempt >= c.maxRetries {
			return failure
		}
		if !sleep(ctx, waitBefore(attempt+1, retryAfter)) {
			return failure
		}
	}
}

// notBuilt is a request that could not be built, which no retry fixes.
type notBuilt struct{ err error }

func (e *notBuilt) Error() string { return e.err.Error() }

// send makes one attempt and reads its answer in full, within the timeout.
func (c *Client) send(ctx context.Context, method, target string, headers http.Header, body []byte) (*http.Response, []byte, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		// The answer is read in full below, so nothing outlives the attempt.
		defer cancel()
	}
	var sent io.Reader
	if body != nil {
		sent = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, target, sent)
	if err != nil {
		return nil, nil, &notBuilt{err}
	}
	request.Header = headers.Clone()
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the answer: %w", err)
	}
	return response, text, nil
}

// retryable reports whether a refusal says "send it again": nothing was
// wrong with the request.
func retryable(refused *Error) bool {
	switch refused.Status {
	case 408, 429, 500, 502, 503, 504:
		return true
	}
	return refused.Code == "idempotency.in_progress"
}

// waitBefore is how long to wait before retry number attempt (1, 2, ...):
// what the API asked for, or a wait that grows with each retry.
func waitBefore(attempt int, retryAfter string) time.Duration {
	if retryAfter != "" {
		asked, err := strconv.ParseFloat(strings.TrimSpace(retryAfter), 64)
		if err == nil && asked >= 0 && !math.IsInf(asked, 0) {
			return min(time.Duration(asked*float64(time.Second)), longestWait)
		}
	}
	ceiling := min(0.5*math.Pow(2, float64(attempt-1)), 8)
	seconds := ceiling * (0.5 + mathrand.Float64()/2)
	return time.Duration(seconds * float64(time.Second))
}

// sleep waits, and reports false when the context ended first.
func sleep(ctx context.Context, wait time.Duration) bool {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// newUUID returns a random (version 4) UUID.
func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		for i := range b {
			b[i] = byte(mathrand.IntN(256))
		}
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// refusal reads the API's error out of an answer. A body that is not the
// API's JSON (a proxy's page, say) still gives an error with a code.
func refusal(response *http.Response, text []byte) *Error {
	var answer struct {
		Code      string  `json:"code"`
		Message   string  `json:"message"`
		RequestID string  `json:"request_id"`
		Issues    []Issue `json:"issues"`
	}
	if err := json.Unmarshal(text, &answer); err != nil {
		answer.Code, answer.Message, answer.RequestID, answer.Issues = "", "", "", nil
	}
	refused := &Error{
		Code:      answer.Code,
		Message:   answer.Message,
		Status:    response.StatusCode,
		RequestID: answer.RequestID,
		Issues:    answer.Issues,
	}
	if refused.Code == "" {
		refused.Code = "server.error"
	}
	if refused.Message == "" {
		refused.Message = fmt.Sprintf("The request failed with status %d.", response.StatusCode)
	}
	if refused.RequestID == "" {
		refused.RequestID = response.Header.Get("x-request-id")
	}
	if refused.Issues == nil {
		refused.Issues = []Issue{}
	}
	return refused
}

// setQuery adds one query parameter. A nil pointer is a parameter left out.
func setQuery(query url.Values, name string, value any) {
	switch value := value.(type) {
	case string:
		query.Set(name, value)
	case int64:
		query.Set(name, strconv.FormatInt(value, 10))
	case float64:
		query.Set(name, strconv.FormatFloat(value, 'f', -1, 64))
	case bool:
		// The API reads booleans as JSON writes them.
		query.Set(name, strconv.FormatBool(value))
	case *string:
		if value != nil {
			setQuery(query, name, *value)
		}
	case *int64:
		if value != nil {
			setQuery(query, name, *value)
		}
	case *float64:
		if value != nil {
			setQuery(query, name, *value)
		}
	case *bool:
		if value != nil {
			setQuery(query, name, *value)
		}
	}
}

// Ptr returns a pointer to value, for the optional fields of a body or of
// query parameters: wonkka.Ptr(true).
func Ptr[T any](value T) *T { return &value }

// String returns a pointer to value.
func String(value string) *string { return &value }

// Int returns a pointer to value, as the API's integers are typed.
func Int(value int64) *int64 { return &value }

// Bool returns a pointer to value.
func Bool(value bool) *bool { return &value }

// Nullable is a field of a body that tells three things apart: left out
// (the zero value, which changes nothing), a value (Value), and an explicit
// JSON null that clears what is stored (Null).
//
// It is a map so that encoding/json's omitempty drops the zero value, which
// it cannot do for a struct.
type Nullable[T any] map[bool]T

// Value is a field set to value.
func Value[T any](value T) Nullable[T] { return Nullable[T]{true: value} }

// Null is a field sent as JSON null, to clear it.
func Null[T any]() Nullable[T] {
	var zero T
	return Nullable[T]{false: zero}
}

// Get returns the value and whether there is one: false for a field that is
// null or was left out.
func (n Nullable[T]) Get() (T, bool) {
	value, ok := n[true]
	return value, ok
}

// IsNull reports whether the field is an explicit null.
func (n Nullable[T]) IsNull() bool {
	_, null := n[false]
	return null
}

// IsSet reports whether the field is sent at all, as a value or as null.
func (n Nullable[T]) IsSet() bool { return len(n) > 0 }

// MarshalJSON writes the value, or null.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if value, ok := n[true]; ok {
		return json.Marshal(value)
	}
	return []byte("null"), nil
}

// UnmarshalJSON reads a value or null.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*n = Null[T]()
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*n = Value(value)
	return nil
}

// Page is one page of a list, as every List method answers it.
type Page[T any] interface {
	// PageData returns the items of the page.
	PageData() []T
	// PageNextCursor returns the cursor of the next page; nil on the last.
	PageNextCursor() *string
}

// cursorParams is the query of a List method: Paginate moves its cursor.
type cursorParams[P any] interface {
	*P
	setCursor(cursor *string)
}

// Paginate walks every item of a list, page after page, asking for the
// next page only when the loop reaches it:
//
//	for product, err := range wonkka.Paginate(ctx, client.Products.List, nil) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(product.Name)
//	}
//
// params may be nil; it is not modified. After an error the walk ends.
func Paginate[T, P any, L Page[T], PP cursorParams[P]](
	ctx context.Context,
	list func(context.Context, *P) (L, error),
	params *P,
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var query P
		if params != nil {
			query = *params
		}
		for {
			page, err := list(ctx, &query)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			items := page.PageData()
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			next := page.PageNextCursor()
			// The events feed keeps its cursor on an empty page: nothing is left.
			if next == nil || *next == "" || len(items) == 0 {
				return
			}
			PP(&query).setCursor(next)
		}
	}
}

// Collect returns every item of a list in one slice. For a long list,
// range over Paginate instead, which holds one page at a time.
func Collect[T, P any, L Page[T], PP cursorParams[P]](
	ctx context.Context,
	list func(context.Context, *P) (L, error),
	params *P,
) ([]T, error) {
	all := []T{}
	for item, err := range Paginate[T, P, L, PP](ctx, list, params) {
		if err != nil {
			return nil, err
		}
		all = append(all, item)
	}
	return all, nil
}

// ErrWebhook is what every failure of VerifyWebhook wraps: the request must
// not be trusted.
var ErrWebhook = errors.New("wonkka: webhook not verified")

type verification struct {
	tolerance time.Duration
	now       func() time.Time
}

// VerifyOption changes how VerifyWebhook checks a request.
type VerifyOption func(*verification)

// WithTolerance sets how far from now a webhook's timestamp may be. It is
// five minutes unless set.
func WithTolerance(tolerance time.Duration) VerifyOption {
	return func(v *verification) { v.tolerance = tolerance }
}

// VerifyWebhook returns the event of a webhook, once its signature is
// checked. body is the raw request body, before any parsing. The error
// wraps ErrWebhook when the request does not come from Wonkka, was altered,
// or its timestamp is further from now than the tolerance.
func VerifyWebhook(body []byte, headers http.Header, secret string, options ...VerifyOption) (*Event, error) {
	check := verification{tolerance: 5 * time.Minute, now: time.Now}
	for _, option := range options {
		option(&check)
	}
	id := header(headers, "webhook-id")
	timestamp := header(headers, "webhook-timestamp")
	signatures := header(headers, "webhook-signature")
	if id == "" || timestamp == "" || signatures == "" {
		return nil, fmt.Errorf("%w: the signature headers are missing", ErrWebhook)
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: the timestamp is not a number", ErrWebhook)
	}
	age := check.now().Sub(time.Unix(seconds, 0))
	if age > check.tolerance || age < -check.tolerance {
		return nil, fmt.Errorf("%w: the timestamp is too far from now", ErrWebhook)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil {
		return nil, fmt.Errorf("%w: the secret is not valid base64", ErrWebhook)
	}
	// An empty key would accept a signature anyone can compute.
	if len(key) == 0 {
		return nil, fmt.Errorf("%w: the secret is empty", ErrWebhook)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + timestamp + "."))
	mac.Write(body)
	expected := []byte(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	// Several signatures are sent while a secret is being rotated.
	matched := false
	for _, signature := range strings.Fields(signatures) {
		version, value, _ := strings.Cut(signature, ",")
		if version == "v1" && subtle.ConstantTimeCompare([]byte(value), expected) == 1 {
			matched = true
		}
	}
	if !matched {
		return nil, fmt.Errorf("%w: the signature does not match", ErrWebhook)
	}
	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, fmt.Errorf("%w: the body is not an event: %v", ErrWebhook, err)
	}
	return &event, nil
}

// header finds a header whatever its case: http.Header.Get only finds the
// keys net/http canonicalized, not those of a map filled by hand.
func header(headers http.Header, name string) string {
	if value := headers.Get(name); value != "" {
		return value
	}
	for key, values := range headers {
		if strings.EqualFold(key, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}
