# Wonkka Go SDK

The official client for the [Wonkka API](https://wonkka.app/developers). It
uses only the standard library and needs Go 1.23 or later.

```bash
go get github.com/senit-labs/wonkka-go
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	wonkka "github.com/senit-labs/wonkka-go"
)

func main() {
	client := wonkka.New(os.Getenv("WONKKA_API_KEY"))

	orders, err := client.Orders.List(context.Background(), &wonkka.OrdersListParams{
		Status: wonkka.String("confirmed"),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, order := range orders.Data {
		fmt.Println(order.Reference)
	}
}
```

A key that starts with `wk_test_` talks to the sandbox: no money moves and no
real customer is written to.

Every call takes a `context.Context` and returns a pointer to its answer and
an error. `wonkka.New` takes options:

```go
client := wonkka.New(
	os.Getenv("WONKKA_API_KEY"),
	wonkka.WithTimeout(10*time.Second), // for each answer; 30 seconds unless set
	wonkka.WithMaxRetries(3),           // 2 unless set; 0 never retries
)
```

`wonkka.WithBaseURL` points it at another address and
`wonkka.WithHTTPClient` sends the requests through your own `http.Client`.
The address must be `https`: over `http` the key would travel in the clear,
so only `localhost` is taken that way, and a call to anything else fails
before it is sent.

## Retries and idempotency

A request that got no answer (the connection failed, or the timeout passed)
or that failed on Wonkka's side (408, 429, 500, 502, 503, 504, or the code
`idempotency.in_progress`) is sent again, up to `WithMaxRetries` times. The
client waits between attempts: what the `Retry-After` header asks, or a
little longer each time.

Every request that is not a `GET` carries an `Idempotency-Key`, made once
per call and kept on its retries, so a write whose answer was lost is
answered again and never applied twice. There is nothing to set up.

## Optional and nullable fields

Query parameters and the optional fields of a body are pointers: nil is left
out. `wonkka.String`, `wonkka.Int`, `wonkka.Bool` and `wonkka.Ptr` make one
from a value.

```go
products, err := client.Products.List(ctx, &wonkka.ProductsListParams{
	Limit:  wonkka.Int(100),
	Active: wonkka.Bool(true),
})
```

A pointer with `omitempty` cannot send an explicit `null`, which is how a
partial update clears a field. The fields of a body that may be both left
out and `null` (those of `CustomerWrite`, the `Stock` of `ProductWrite`) are
therefore a `wonkka.Nullable[T]`, which tells the three apart:

```go
customer, err := client.Customers.Sync(ctx, "ext:C-1", &wonkka.CustomerWrite{
	Name:  wonkka.Value("Paula"), // set
	Email: wonkka.Null[string](), // cleared: sent as null
	// Phone is left out: unchanged
}, nil)
```

An optional list of a body is a pointer to a slice, because an empty list
says something a missing one does not ("no prices any more"):

```go
product := wonkka.ProductWrite{
	ExternalID:    "P-1",
	PaymentPrices: wonkka.Ptr([]wonkka.ProductWritePaymentPricesItem{}), // sent as []
	// Components is nil: left out, unchanged
}
```

In an answer, a field that may be `null` is a pointer (nil when it is), an
enum is a `string` whose values are listed in its comment, and what an event
is about (`Event.Data`) is a `json.RawMessage` to decode into the struct its
`Type` names.

## Every page of a list

`wonkka.Paginate` walks every item, asking for the next page only when the
loop reaches it.

```go
params := &wonkka.ProductsListParams{Limit: wonkka.Int(100)}
for product, err := range wonkka.Paginate(ctx, client.Products.List, params) {
	if err != nil {
		return err
	}
	fmt.Println(product.Name)
}
```

`wonkka.Collect` takes the same arguments and returns them all in one slice.

## Errors

A request the API refuses returns a `*wonkka.Error`. Branch on its `Code`,
which never changes; the `Message` is for people. It also carries the HTTP
`Status`, the `RequestID` to quote to support and, for an invalid request,
the `Issues` of each field.

```go
_, err := client.Orders.Progress(ctx, orderID, &wonkka.OrderProgress{Status: "ready"})
var refused *wonkka.Error
if errors.As(err, &refused) && refused.Code == "order.cannot_move" {
	// The order is already past that step.
} else if err != nil {
	return err
}
```

A request that never got an answer, once its retries ran out, returns a
`*wonkka.ConnectionError` instead; it wraps the cause, so `errors.Is(err,
context.DeadlineExceeded)` tells a timeout apart.

```go
var unreachable *wonkka.ConnectionError
if errors.As(err, &unreachable) {
	// Wonkka could not be reached: try again later.
}
```

## Webhooks

`wonkka.VerifyWebhook` checks the signature against the raw body and returns
the event. Its error wraps `wonkka.ErrWebhook` when the request does not come
from Wonkka, was altered, or is more than five minutes old
(`wonkka.WithTolerance` changes that).

```go
// Read once, when the program starts: an unset variable stops it there
// instead of leaving an endpoint that verifies nothing.
var webhookSecret = func() string {
	secret := os.Getenv("WONKKA_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("WONKKA_WEBHOOK_SECRET is not set")
	}
	return secret
}()

func handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "unreadable", http.StatusBadRequest)
		return
	}
	event, err := wonkka.VerifyWebhook(body, r.Header, webhookSecret)
	if err != nil {
		http.Error(w, "not verified", http.StatusBadRequest)
		return
	}
	if event.Type == "order.created" {
		var order wonkka.Order
		if err := json.Unmarshal(event.Data, &order); err != nil {
			http.Error(w, "unreadable", http.StatusBadRequest)
			return
		}
	}
}
```

The client (`api.go`) is generated from the API's contract, so its methods
and types are always the ones the API answers with.

MIT licensed.
