// The server of an app: the app signs in and trades through it, and it hears what happens to their orders.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/TradersPost/traderspost-go-relay"
	"github.com/TradersPost/traderspost-go-sdk"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app, err := relay.New(ctx, relay.Config{
		Name:            "Example app",
		API:             "https://api.traderspost.io",
		Address:         "http://localhost:8010",
		ClientAddresses: []string{"http://localhost/"},
		Scopes:          []traderspost.Scope{traderspost.ScopeReadAccount, traderspost.ScopeReadTrading, traderspost.ScopeStreamTrading},
		Allowed: []relay.Allow{
			{Method: http.MethodGet, Path: regexp.MustCompile(`^/v1/(account|connections|connection-accounts)$`)},
			{Method: http.MethodPost, Path: regexp.MustCompile(`^/v1/streaming/sessions$`)},
		},
		// Your own code. It runs while the app is open, or with AlwaysOn for as long as somebody is signed in.
		Start: func(who *relay.Person) {
			who.Subscribe(traderspost.TradingStream, traderspost.StreamSubscription{Channels: []traderspost.StreamChannel{traderspost.StreamChannelOrders}})
		},
		Happened: func(_ context.Context, _ *relay.Person, message traderspost.StreamMessage) {
			if order, ok := message.(*traderspost.OrderMessage); ok {
				log.Printf("An order: %s", order.Event)
			}
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	web := &http.Server{Addr: "localhost:8010", Handler: app, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = web.Close()
	}()
	if err := web.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	app.Wait() // another process can go on with your own code at once
}
