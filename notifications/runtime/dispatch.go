package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// ProviderSend must acknowledge actual delivery and deduplicate by the supplied
// idempotency key, including a retry after an acknowledgement was lost.
type ProviderSend func(context.Context, DeliveryReceipt, DeliverySubmit) error

func NewHTTPDeliverySender(origin, token string, client *http.Client) (ProviderSend, error) {
	transport, err := NewHTTPDeliveryAuthority(origin, token, client)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, receipt DeliveryReceipt, delivery DeliverySubmit) error {
		payload, err := json.Marshal(struct {
			Receipt  DeliveryReceipt `json:"receipt"`
			Delivery DeliverySubmit  `json:"delivery"`
		}{receipt, delivery})
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, transport.origin+"/v1/notifications/send", bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+transport.bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", receipt.IdempotencyKey)
		res, err := transport.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return errors.New("delivery provider did not acknowledge delivery")
		}
		var ack struct {
			ID     string `json:"deliveryId"`
			Key    string `json:"idempotencyKey"`
			Status string `json:"status"`
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, 4097))
		if err != nil || len(raw) > 4096 || decodeStrict(bytes.NewReader(raw), &ack) != nil ||
			ack.ID != receipt.ID || ack.Key != receipt.IdempotencyKey || ack.Status != "delivered" {
			return errors.New("delivery provider acknowledgement does not match the receipt")
		}
		return nil
	}, nil
}

// DispatchOne serializes sending with cancellation. Approval must be checked
// for the stored scope again, regardless of the admission-time decision.
func (a *DeliveryAPI) DispatchOne(ctx context.Context, principal DeliveryPrincipal, send ProviderSend, ready func() bool, now time.Time) error {
	a.dispatchMu.Lock()
	defer a.dispatchMu.Unlock()
	if ctx.Err() != nil || !ready() {
		return nil
	}
	record, ok := a.store.nextPending(principal.Tenant, now.Unix())
	if !ok {
		return nil
	}
	decision, err := a.consent(ctx, principal, record.Request)
	if err != nil {
		return a.store.retry(record.Receipt.ID, now)
	}
	if !decision.Owner || !decision.Consent {
		_, err = a.store.SetStatus(record.Receipt.ID, "cancelled")
		return err
	}
	verified, err := a.provenance(ctx, record.Request)
	if err != nil || !verified {
		return a.store.retry(record.Receipt.ID, now)
	}
	if ctx.Err() != nil || !ready() {
		return nil
	}
	if err := send(ctx, record.Receipt, record.Request); err != nil {
		return a.store.retry(record.Receipt.ID, now)
	}
	_, err = a.store.MarkDelivered(record.Receipt.ID)
	return err
}

func (s *DeliveryStore) nextPending(tenant string, now int64) (privateDeliveryRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var next privateDeliveryRecord
	if s.closed {
		return next, false
	}
	for _, record := range s.data.Records {
		if record.Request.Tenant != tenant || record.Receipt.Status != "pending" || record.RetryAt > now {
			continue
		}
		if next.Receipt.ID == "" || record.RetryAt < next.RetryAt ||
			(record.RetryAt == next.RetryAt && record.Receipt.ID < next.Receipt.ID) {
			next = record
		}
	}
	return next, next.Receipt.ID != ""
}

func (s *DeliveryStore) retry(id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("delivery store is closed")
	}
	next := deliveryDisk{Schema: s.data.Schema, Records: make(map[string]privateDeliveryRecord, len(s.data.Records))}
	found := false
	for key, record := range s.data.Records {
		if record.Receipt.ID == id && record.Receipt.Status == "pending" {
			found = true
			record.Attempts++
			record.Receipt.Version++
			if record.Attempts >= 5 {
				record.Receipt.Status = "failed"
				record.RetryAt = 0
			} else {
				record.RetryAt = now.Add((1 << record.Attempts) * time.Second).Unix()
			}
		}
		next.Records[key] = record
	}
	if !found {
		return errors.New("pending delivery not found")
	}
	return s.save(next)
}
