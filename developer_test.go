package robase

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestTestMode(t *testing.T) {
	c, err := New("robe_test_abc")
	if err != nil || !c.TestMode() {
		t.Fatalf("test key: mode=%v err=%v", c.TestMode(), err)
	}
	if c, _ = New("robe_abc"); c.TestMode() {
		t.Fatal("a live key reads as test")
	}
}

func TestSandboxInboxAndReset(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/sandbox/inbox":
			if got := r.URL.Query().Get("phone_number"); got != "+2348030000000" {
				t.Errorf("phone_number = %q", got)
			}
			w.Write([]byte(`{"data":[{"id":"m1","kind":"otp","phone_number":"+2348030000000","body":"Your code is 123456","outcome":"delivered","created_at":"2026-12-29T10:00:00Z"}],"total":1,"limit":50,"offset":0}`))
		case "POST /v1/sandbox/reset":
			w.Write([]byte(`{"credits":10000}`))
		default:
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
	}))
	page, err := c.Sandbox.Inbox(context.Background(), SandboxInboxParams{PhoneNumber: "+2348030000000"})
	if err != nil || page.Total != 1 || page.Data[0].Body != "Your code is 123456" {
		t.Fatalf("Inbox: %+v err=%v", page, err)
	}
	credits, err := c.Sandbox.Reset(context.Background())
	if err != nil || credits != 10000 {
		t.Fatalf("Reset: %d err=%v", credits, err)
	}
}

func TestOTPSendSandboxCode(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":"o1","status":"pending","sandbox":{"code":"123456"}}`))
	}))
	got, err := c.OTP.Send(context.Background(), SendOTPParams{PhoneNumber: "+2348030000000"})
	if err != nil || got.Sandbox == nil || got.Sandbox.Code != "123456" {
		t.Fatalf("Send: %+v err=%v", got, err)
	}
}

func TestRequestsListAndGet(t *testing.T) {
	from := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/requests":
			q := r.URL.Query()
			if q.Get("status") != "error" || q.Get("from") != "2026-12-29T10:00:00Z" || q.Get("limit") != "10" || q.Has("method") {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"id":"req_1","method":"POST","path":"/v1/sms/send","status":403,"error_type":"prefix_blocked","duration_ms":4,"created_at":"2026-12-29T10:00:01Z"}],"total":1,"limit":10,"offset":0}`))
		case "/v1/requests/req_1":
			w.Write([]byte(`{"id":"req_1","method":"POST","path":"/v1/sms/send","status":403,"request_body":"{}","duration_ms":4,"created_at":"2026-12-29T10:00:01Z"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":{"type":"request_not_found","message":"request not found"}}`))
		}
	}))
	page, err := c.Requests.List(context.Background(), ListRequestsParams{Status: "error", ListParams: ListParams{From: from, Limit: 10}})
	if err != nil || len(page.Data) != 1 || page.Data[0].ErrorType != "prefix_blocked" {
		t.Fatalf("List: %+v err=%v", page, err)
	}
	one, err := c.Requests.Get(context.Background(), "req_1")
	if err != nil || one.RequestBody != "{}" {
		t.Fatalf("Get: %+v err=%v", one, err)
	}
	if _, err = c.Requests.Get(context.Background(), "req_x"); !errors.Is(err, ErrRequestNotFound) {
		t.Fatalf("missing: err=%v", err)
	}
	if _, err = c.Requests.Get(context.Background(), ""); err == nil {
		t.Fatal("empty id passed")
	}
}

func TestEventsListGetReplay(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/events":
			if r.URL.RawQuery != "status=failed&type=sms.failed" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"id":"d-1","type":"sms.failed","status":"failed","status_code":500,"url":"https://example.com/hook","attempt_count":3,"created_at":"2026-12-29T10:00:00Z"}],"total":1,"limit":25,"offset":0}`))
		case "GET /v1/events/d-1":
			w.Write([]byte(`{"id":"d-1","type":"sms.failed","status":"failed","url":"https://example.com/hook","attempt_count":3,"created_at":"2026-12-29T10:00:00Z","attempts":[{"attempt":1,"trigger":"auto","status_code":500,"duration_ms":12,"created_at":"2026-12-29T10:00:00Z"}]}`))
		case "POST /v1/events/d-1/replay":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("no idempotency key")
			}
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"id":"d-1","type":"sms.failed","status":"pending"}`))
		default:
			w.WriteHeader(http.StatusConflict)
			w.Write([]byte(`{"error":{"type":"webhook_not_configured","message":"save a public webhook URL first"}}`))
		}
	}))
	ctx := context.Background()
	page, err := c.Events.List(ctx, ListEventsParams{Status: EventFailed, Type: "sms.failed"})
	if err != nil || page.Data[0].StatusCode == nil || *page.Data[0].StatusCode != 500 {
		t.Fatalf("List: %+v err=%v", page, err)
	}
	one, err := c.Events.Get(ctx, "d-1")
	if err != nil || len(one.Attempts) != 1 || one.Attempts[0].Trigger != "auto" {
		t.Fatalf("Get: %+v err=%v", one, err)
	}
	res, err := c.Events.Replay(ctx, "d-1")
	if err != nil || res.Status != EventPending {
		t.Fatalf("Replay: %+v err=%v", res, err)
	}
	if _, err = c.Events.Replay(ctx, "d-2"); !errors.Is(err, ErrWebhookNotConfigured) {
		t.Fatalf("no endpoint: err=%v", err)
	}
}
