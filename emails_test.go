package robase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestEmailsSend(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/emails" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("no idempotency key on a send")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		if body["from"] != "Acme <hello@mail.acme.com>" || body["subject"] != "Your receipt" {
			t.Errorf("body %v", body)
		}
		if _, ok := body["cc"]; ok {
			t.Error("empty cc was sent")
		}
		w.Write([]byte(`{"id":"em_1"}`))
	}))
	got, err := c.Emails.Send(context.Background(), SendEmailParams{
		From: "Acme <hello@mail.acme.com>", To: []string{"ada@example.com"},
		Subject: "Your receipt", HTML: "<p>Thank you.</p>",
	})
	if err != nil || got.ID != "em_1" {
		t.Fatalf("Send: %+v, %v", got, err)
	}
}

func TestEmailsSendBatch(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 2 {
			t.Errorf("body is not a list of 2: %v", err)
		}
		if r.URL.Path != "/v1/emails/batch" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"data":[{"id":"em_1"},{"id":"em_2"}]}`))
	}))
	one := SendEmailParams{From: "hello@mail.acme.com", To: []string{"ada@example.com"}, Subject: "Hi", Text: "Hello"}
	got, err := c.Emails.SendBatch(context.Background(), []SendEmailParams{one, one})
	if err != nil || len(got) != 2 || got[1].ID != "em_2" {
		t.Fatalf("SendBatch: %+v, %v", got, err)
	}
}

func TestEmailsGetAndList(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/emails/em_1":
			w.Write([]byte(`{"object":"email","id":"em_1","to":["ada@example.com"],"html":null,"text":"Hello","last_event":"delivered","created_at":"2026-12-31T08:00:00Z"}`))
		case "/v1/emails":
			if r.URL.Query().Get("limit") != "10" || r.URL.Query().Get("after") != "em_0" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"object":"list","has_more":true,"data":[{"id":"em_1","last_event":"sent"}]}`))
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}))
	email, err := c.Emails.Get(context.Background(), "em_1")
	if err != nil || email.LastEvent != "delivered" || email.HTML != nil || email.Text == nil || *email.Text != "Hello" {
		t.Fatalf("Get: %+v, %v", email, err)
	}
	page, err := c.Emails.List(context.Background(), ListEmailsParams{Limit: 10, After: "em_0"})
	if err != nil || !page.HasMore || len(page.Data) != 1 {
		t.Fatalf("List: %+v, %v", page, err)
	}
}

func TestEmailsSendRefused(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"type":"domain_not_verified","message":"The domain is not verified."}}`))
	}))
	_, err := c.Emails.Send(context.Background(), SendEmailParams{From: "a@b.co", To: []string{"c@d.co"}, Subject: "s", Text: "t"})
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Type != "domain_not_verified" {
		t.Fatalf("error %v", err)
	}
}

func TestDomains(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/domains":
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id":"dom_1","name":"mail.acme.com","status":"pending","records":[{"record":"DKIM","type":"TXT","name":"robase._domainkey.mail","value":"p=MIIB","status":"pending"}]}`))
		case "POST /v1/domains/dom_1/verify":
			w.Write([]byte(`{"id":"dom_1","name":"mail.acme.com","status":"verified"}`))
		case "GET /v1/domains":
			w.Write([]byte(`{"object":"list","has_more":false,"data":[{"id":"dom_1","name":"mail.acme.com","status":"verified"}]}`))
		case "GET /v1/domains/dom_1":
			w.Write([]byte(`{"id":"dom_1","name":"mail.acme.com","status":"verified"}`))
		case "DELETE /v1/domains/dom_1":
			if r.Header.Get("Idempotency-Key") != "" {
				t.Error("idempotency key on a delete")
			}
			w.Write([]byte(`{"object":"domain","id":"dom_1","deleted":true}`))
		default:
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
	}))
	ctx := context.Background()
	d, err := c.Domains.Create(ctx, "mail.acme.com")
	if err != nil || len(d.Records) != 1 || d.Records[0].Type != "TXT" {
		t.Fatalf("Create: %+v, %v", d, err)
	}
	if d, err = c.Domains.Verify(ctx, "dom_1"); err != nil || d.Status != "verified" {
		t.Fatalf("Verify: %+v, %v", d, err)
	}
	if list, err := c.Domains.List(ctx); err != nil || len(list) != 1 {
		t.Fatalf("List: %+v, %v", list, err)
	}
	if d, err = c.Domains.Get(ctx, "dom_1"); err != nil || d.ID != "dom_1" {
		t.Fatalf("Get: %+v, %v", d, err)
	}
	if err := c.Domains.Delete(ctx, "dom_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
