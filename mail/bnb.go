package mail

import (
	"github.com/420integrated/420-integrated/internal/bnbnotice"
	"net/http"
)

func (h HTTPHandler) bnb(w http.ResponseWriter, r *http.Request) {
	c, err := bnbnotice.Open(r, "420Mail")
	if err != nil {
		w.WriteHeader(403)
		return
	}
	h.deliverBnB(w, r, c)
}

func (h HTTPHandler) deliverBnB(w http.ResponseWriter, r *http.Request, c *bnbnotice.Call) {
	if err := c.Refresh(); err != nil {
		w.WriteHeader(503)
		return
	}
	if !c.Route.Consent {
		c.Reply(w, "suppressed")
		return
	}
	sender := c.Config.Sender
	if sender == "" || h.Service == nil {
		w.WriteHeader(503)
		return
	}
	d, err := h.Service.QueueDelivery(r.Context(), sender, SendRequest{
		Sender: sender, Recipient: c.Route.Destination, Subject: "Private 420BnB update",
		Body: "Open 420BnB to review your private update.", Source: ServiceID, IdempotencyKey: c.ID})
	if err != nil {
		w.WriteHeader(503)
		return
	}
	if d.Status == DeliveryQueued || d.Status == DeliveryRetrying || d.Status == DeliverySending {
		if err := c.Refresh(); err != nil {
			w.WriteHeader(503)
			return
		}
		if !c.Route.Consent {
			c.Reply(w, "suppressed")
			return
		}
		d, err = h.Service.ProcessDelivery(r.Context(), sender, d.ID)
		if err != nil {
			w.WriteHeader(503)
			return
		}
	}
	switch d.Status {
	case DeliveryDelivered:
		c.Reply(w, "delivered")
	case DeliveryFailed, DeliveryCancelled:
		c.Reply(w, "permanent_failure")
	default:
		c.Reply(w, "queued")
	}
}
