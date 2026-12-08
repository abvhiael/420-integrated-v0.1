package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDispatchRechecksConsentPersistsRetryAndHonorsCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private.json")
	db, err := OpenDeliveryStore(path)
	if err != nil {
		t.Fatal(err)
	}
	req := testDelivery()
	first, _, err := db.Enqueue(req)
	if err != nil {
		t.Fatal(err)
	}
	p := DeliveryPrincipal{"bet-worker", "420bet"}
	consent := true
	makeAPI := func(s *DeliveryStore) *DeliveryAPI {
		a, err := NewDeliveryAPI(s, func(context.Context, string) (DeliveryPrincipal, error) { return p, nil },
			func(context.Context, DeliveryPrincipal, DeliverySubmit) (DeliveryDecision, error) {
				return DeliveryDecision{true, consent}, nil
			},
			func(context.Context, DeliverySubmit) (bool, error) { return true, nil })
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	api := makeAPI(db)
	now := time.Unix(1700000000, 0)
	calls := 0
	ready := func() bool { return true }
	sender := func(_ context.Context, r DeliveryReceipt, d DeliverySubmit) error {
		calls++
		if r.IdempotencyKey != d.IdempotencyKey {
			t.Fatal("delivery key changed")
		}
		if calls == 1 {
			return errors.New("provider temporarily unavailable")
		}
		return nil
	}
	if err := api.DispatchOne(context.Background(), p, sender, ready, now); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenDeliveryStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api = makeAPI(db)
	if err := api.DispatchOne(context.Background(), p, sender, ready, now); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("restart lost retry deadline")
	}
	if err := api.DispatchOne(context.Background(), p, sender, ready, now.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	record, _ := db.Find(first.ID)
	if calls != 2 || record.Receipt.Status != "delivered" {
		t.Fatalf("ack not persisted: %v", record.Receipt)
	}
	req.IdempotencyKey = strings.Repeat("f", 64)
	req.Event.EventID = strings.Repeat("f", 64)
	revoked, _, err := db.Enqueue(req)
	if err != nil {
		t.Fatal(err)
	}
	consent = false
	if err := api.DispatchOne(context.Background(), p, sender, ready, now); err != nil {
		t.Fatal(err)
	}
	record, _ = db.Find(revoked.ID)
	if calls != 2 || record.Receipt.Status != "cancelled" {
		t.Fatal("revoked request was not cancelled before dispatch")
	}
	req.IdempotencyKey = strings.Repeat("e", 64)
	req.Event.EventID = strings.Repeat("e", 64)
	cancelled, _, err := db.Enqueue(req)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest("POST", "/v1/deliveries/"+cancelled.ID+"/cancel", nil))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	consent = true
	if err := api.DispatchOne(context.Background(), p, sender, ready, now); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("cancelled request dispatched")
	}
}

func TestHTTPDeliveryProviderAcknowledgementBindsReceipt(t *testing.T) {
	receipt := DeliveryReceipt{ID: "receipt", IdempotencyKey: strings.Repeat("a", 64), Status: "pending"}
	id := "other"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/notifications/send" || r.Header.Get("Idempotency-Key") != receipt.IdempotencyKey {
			http.Error(w, "wrong request", 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"deliveryId": id, "idempotencyKey": receipt.IdempotencyKey, "status": "delivered"})
	}))
	defer server.Close()
	client := server.Client()
	client.Timeout = time.Second
	sender, err := NewHTTPDeliverySender(server.URL, strings.Repeat("x", 32), client)
	if err != nil {
		t.Fatal(err)
	}
	if err := sender(context.Background(), receipt, testDelivery()); err == nil {
		t.Fatal("unbound acknowledgement accepted")
	}
	id = receipt.ID
	if err := sender(context.Background(), receipt, testDelivery()); err != nil {
		t.Fatal(err)
	}
}
