package wonkka

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNullableTellsLeftOutFromNull(t *testing.T) {
	for want, body := range map[string]CustomerWrite{
		`{}`:                          {},
		`{"name":"Paula"}`:            {Name: Value("Paula")},
		`{"name":null,"email":"a@b"}`: {Name: Null[string](), Email: Value("a@b")},
		`{"document":null}`:           {Document: Null[CustomerWriteDocument]()},
	} {
		got, err := json.Marshal(body)
		if err != nil || string(got) != want {
			t.Errorf("got %s (%v), want %s", got, err, want)
		}
	}
	var read CustomerWrite
	if err := json.Unmarshal([]byte(`{"name":null,"phone":"1"}`), &read); err != nil {
		t.Fatal(err)
	}
	phone, ok := read.Phone.Get()
	if !read.Name.IsNull() || !ok || phone != "1" || read.Email.IsSet() {
		t.Errorf("read %+v", read)
	}
}

func TestRequestAndRefusal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/products/a%2Fb":
			if r.Header.Get("Authorization") != "Bearer wk_test_1" || r.URL.RawQuery != "location_id=loc_1" {
				t.Errorf("sent %v %q", r.Header, r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"id":"prod_1","name":"Pan","price":null,"later_field":1}`)
		case "/products":
			if r.URL.RawQuery != "active=false&limit=2" {
				t.Errorf("query %q", r.URL.RawQuery)
			}
			w.Header().Set("x-request-id", "req_header")
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprint(w, "<html>Bad gateway</html>")
		default:
			w.WriteHeader(http.StatusUnprocessableEntity)
			fmt.Fprint(w, `{"code":"request.invalid","message":"No.","request_id":"req_body","issues":[{"path":"limit","message":"Too big."}]}`)
		}
	}))
	defer server.Close()
	client := New("wk_test_1", WithBaseURL(server.URL+"/"), WithMaxRetries(0))
	ctx := context.Background()

	product, err := client.Products.Retrieve(ctx, "a/b", &ProductsRetrieveParams{LocationID: String("loc_1")})
	if err != nil || product.Name != "Pan" || product.Price != nil {
		t.Fatalf("got %+v, %v", product, err)
	}

	var refused *Error
	_, err = client.Products.List(ctx, &ProductsListParams{Limit: Int(2), Active: Bool(false)})
	if !errors.As(err, &refused) || refused.Code != "server.error" || refused.Status != 502 || refused.RequestID != "req_header" || len(refused.Issues) != 0 {
		t.Errorf("got %+v", err)
	}
	_, err = client.Orders.List(ctx, nil)
	if !errors.As(err, &refused) || refused.Code != "request.invalid" || refused.Status != 422 || refused.RequestID != "req_body" || refused.Issues[0].Path != "limit" {
		t.Errorf("got %+v", err)
	}
}

func TestRetries(t *testing.T) {
	var served atomic.Int32
	keys := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := served.Add(1)
		key := r.Header.Get("Idempotency-Key")
		if (r.Method == "GET") != (key == "") {
			t.Errorf("%s carried the Idempotency-Key %q", r.Method, key)
		}
		keys[key] = true
		if r.Header.Get("User-Agent") != "wonkka-go/"+Version {
			t.Errorf("User-Agent %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Retry-After", "0")
		switch {
		case r.URL.Path == "/account":
			w.WriteHeader(http.StatusInternalServerError)
		case r.URL.Path == "/orders":
			w.WriteHeader(http.StatusNotFound)
		case attempt == 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case attempt == 2:
			w.WriteHeader(http.StatusConflict)
			fmt.Fprint(w, `{"code":"idempotency.in_progress","message":"Wait."}`)
		default:
			fmt.Fprint(w, `{"id":"cus_1","name":"Paula"}`)
		}
	}))
	defer server.Close()
	client := New("k", WithBaseURL(server.URL))
	ctx := context.Background()

	customer, err := client.Customers.Sync(ctx, "ext:C-1", &CustomerWrite{Name: Value("Paula")}, nil)
	if err != nil || customer.ID != "cus_1" || served.Load() != 3 {
		t.Errorf("got %+v, %v after %d attempts", customer, err, served.Load())
	}
	if len(keys) != 1 {
		t.Errorf("the retries of one call carried %d keys", len(keys))
	}
	for key := range keys {
		if len(key) != 36 || key[14] != '4' {
			t.Errorf("the key %q is not a version 4 UUID", key)
		}
	}

	var refused *Error
	served.Store(0)
	if _, err := client.Account.Retrieve(ctx); !errors.As(err, &refused) || refused.Status != 500 || served.Load() != 3 {
		t.Errorf("got %v after %d attempts", err, served.Load())
	}
	served.Store(0)
	if _, err := client.Orders.List(ctx, nil); !errors.As(err, &refused) || refused.Status != 404 || served.Load() != 1 {
		t.Errorf("got %v after %d attempts", err, served.Load())
	}
}

func TestNoAnswer(t *testing.T) {
	var served atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if served.Add(1) == 1 {
			// Longer than the client waits.
			time.Sleep(200 * time.Millisecond)
		}
		fmt.Fprint(w, `{"environment":"live"}`)
	}))
	defer server.Close()
	ctx := context.Background()

	client := New("k", WithBaseURL(server.URL), WithTimeout(50*time.Millisecond), WithMaxRetries(0))
	var unreachable *ConnectionError
	if _, err := client.Account.Retrieve(ctx); !errors.As(err, &unreachable) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a slow answer: %v", err)
	}

	served.Store(0)
	client = New("k", WithBaseURL(server.URL), WithTimeout(50*time.Millisecond), WithMaxRetries(1))
	if account, err := client.Account.Retrieve(ctx); err != nil || account.Environment != "live" || served.Load() != 2 {
		t.Errorf("got %+v, %v after %d attempts", account, err, served.Load())
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	served.Store(0)
	if _, err := client.Account.Retrieve(canceled); !errors.As(err, &unreachable) || !errors.Is(err, context.Canceled) || served.Load() != 0 {
		t.Errorf("a canceled call: %v after %d attempts", err, served.Load())
	}
}

func TestWaitBefore(t *testing.T) {
	for retryAfter, want := range map[string]time.Duration{"0": 0, "1": time.Second, "1.5": 1500 * time.Millisecond, "600": time.Minute} {
		if got := waitBefore(1, retryAfter); got != want {
			t.Errorf("Retry-After %q waits %v, want %v", retryAfter, got, want)
		}
	}
	for attempt, ceiling := range map[int]time.Duration{1: 500 * time.Millisecond, 2: time.Second, 3: 2 * time.Second, 9: 8 * time.Second} {
		for _, retryAfter := range []string{"", "soon", "-1"} {
			if got := waitBefore(attempt, retryAfter); got < ceiling/2 || got > ceiling {
				t.Errorf("retry %d waits %v, want between %v and %v", attempt, got, ceiling/2, ceiling)
			}
		}
	}
}

func TestPaginateStops(t *testing.T) {
	served := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served++
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprint(w, `{"data":[{"id":"evt_1"},{"id":"evt_2"}],"next_cursor":"c1"}`)
		case "c1":
			fmt.Fprint(w, `{"data":[{"id":"evt_3"}],"next_cursor":"c2"}`)
		default:
			// The events feed: an empty page that still carries a cursor.
			fmt.Fprint(w, `{"data":[],"next_cursor":"c2"}`)
		}
	}))
	defer server.Close()
	client := New("k", WithBaseURL(server.URL))
	params := &EventsListParams{Limit: Int(2)}

	events, err := Collect(context.Background(), client.Events.List, params)
	if err != nil || len(events) != 3 || events[2].ID != "evt_3" || served != 3 {
		t.Errorf("got %d events over %d requests, %v", len(events), served, err)
	}
	if params.Cursor != nil {
		t.Error("the caller's params were modified")
	}

	served = 0
	for range Paginate(context.Background(), client.Events.List, nil) {
		break
	}
	if served != 1 {
		t.Errorf("a walk left early asked for %d pages", served)
	}
}

func TestVerifyWebhook(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	secret := "whsec_" + base64.StdEncoding.EncodeToString(key)
	body := []byte(`{"id":"evt_1","object":"event","type":"order.created","data":{"object":"order","id":"ord_1"}}`)
	sign := func(at time.Time) http.Header {
		timestamp := strconv.FormatInt(at.Unix(), 10)
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte("evt_1." + timestamp + "."))
		mac.Write(body)
		headers := http.Header{}
		headers.Set("Webhook-Id", "evt_1")
		headers.Set("Webhook-Timestamp", timestamp)
		headers.Set("Webhook-Signature", "v1,bm9wZQ== v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		return headers
	}

	event, err := VerifyWebhook(body, sign(time.Now()), secret)
	if err != nil || event.Type != "order.created" {
		t.Fatalf("got %+v, %v", event, err)
	}
	var order Order
	if err := json.Unmarshal(event.Data, &order); err != nil || order.ID != "ord_1" {
		t.Errorf("data %s, %v", event.Data, err)
	}

	old := sign(time.Now().Add(-10 * time.Minute))
	if _, err := VerifyWebhook(body, old, secret); !errors.Is(err, ErrWebhook) {
		t.Errorf("an old webhook: %v", err)
	}
	if _, err := VerifyWebhook(body, old, secret, WithTolerance(time.Hour)); err != nil {
		t.Errorf("an old webhook within the tolerance: %v", err)
	}
	if _, err := VerifyWebhook(body, sign(time.Now().Add(10*time.Minute)), secret); !errors.Is(err, ErrWebhook) {
		t.Errorf("a webhook from the future: %v", err)
	}
	if _, err := VerifyWebhook(body, http.Header{}, secret); !errors.Is(err, ErrWebhook) {
		t.Errorf("no headers: %v", err)
	}
}

func TestVerifyWebhookRefusesAnEmptySecret(t *testing.T) {
	body := []byte(`{"id":"evt_1","object":"event","type":"order.created"}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	// What anyone can compute: the event signed with a key of no bytes.
	mac := hmac.New(sha256.New, nil)
	mac.Write([]byte("evt_1." + timestamp + "."))
	mac.Write(body)
	headers := http.Header{}
	headers.Set("Webhook-Id", "evt_1")
	headers.Set("Webhook-Timestamp", timestamp)
	headers.Set("Webhook-Signature", "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	for _, secret := range []string{"", "whsec_"} {
		if event, err := VerifyWebhook(body, headers, secret); !errors.Is(err, ErrWebhook) || event != nil {
			t.Errorf("the secret %q: got %+v, %v", secret, event, err)
		}
	}
}

func TestVerifyWebhookRefusesATimestampThatIsNotANumber(t *testing.T) {
	headers := http.Header{}
	headers.Set("Webhook-Id", "evt_1")
	headers.Set("Webhook-Signature", "v1,bm9wZQ==")
	for _, timestamp := range []string{"soon", "NaN", "1e3", " "} {
		headers.Set("Webhook-Timestamp", timestamp)
		if _, err := VerifyWebhook([]byte("{}"), headers, "whsec_c2VjcmV0"); !errors.Is(err, ErrWebhook) {
			t.Errorf("the timestamp %q: %v", timestamp, err)
		}
	}
}

func TestAnEmptyListIsSent(t *testing.T) {
	for want, body := range map[string]any{
		`{"external_id":"P-1"}`:                     ProductWrite{ExternalID: "P-1"},
		`{"external_id":"P-1","payment_prices":[]}`: ProductWrite{ExternalID: "P-1", PaymentPrices: Ptr([]ProductWritePaymentPricesItem{})},
		`{}`:          AssistantKnowledgeWrite{},
		`{"faqs":[]}`: AssistantKnowledgeWrite{Faqs: &[]AssistantKnowledgeWriteFaqsItem{}},
	} {
		got, err := json.Marshal(body)
		if err != nil || string(got) != want {
			t.Errorf("got %s (%v), want %s", got, err, want)
		}
	}
}

func TestNothingIsSentToAnotherPathOrInTheClear(t *testing.T) {
	var served atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	ctx := context.Background()
	client := New("wk_test_1", WithBaseURL(server.URL))

	var refused *Error
	var unreachable *ConnectionError
	for _, id := range []string{".", ".."} {
		_, err := client.Products.Retrieve(ctx, id, nil)
		if err == nil || errors.As(err, &refused) || errors.As(err, &unreachable) {
			t.Errorf("the id %q: %v", id, err)
		}
		if _, err := client.Orders.Cancel(ctx, id, &OrderCancel{}); err == nil {
			t.Errorf("the id %q in the middle of a path was sent", id)
		}
	}
	for _, baseURL := range []string{"http://api.wonkka.app/v1", "http://localhost.example.com/v1", "http://user@127.0.0.1.example.com/v1", "ftp://localhost/v1", "://"} {
		_, err := New("wk_test_1", WithBaseURL(baseURL), WithMaxRetries(0)).Account.Retrieve(ctx)
		if err == nil || errors.As(err, &refused) || errors.As(err, &unreachable) {
			t.Errorf("the base URL %q: %v", baseURL, err)
		}
	}
	if served.Load() != 0 {
		t.Errorf("%d requests were sent", served.Load())
	}
	for _, baseURL := range []string{"https://api.wonkka.app/v1", "http://localhost:8787", "http://127.0.0.1:8787", "http://[::1]:8787", "http://host.docker.internal:8787"} {
		if insecure(baseURL) {
			t.Errorf("the base URL %q was refused", baseURL)
		}
	}
}

func TestAClientPrintsWithoutItsKey(t *testing.T) {
	client := New("wk_live_secret")
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if printed := fmt.Sprintf(format, client); strings.Contains(printed, "wk_live_secret") {
			t.Errorf("%s printed the key: %s", format, printed)
		}
	}
}
