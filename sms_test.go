package robase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSMSSendDecodesResponse(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/sms/send" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{
			"id":"msg_1",
			"phone_number":"+2348012345678",
			"country_code":"NG",
			"credit_cost":1,
			"status":"pending",
			"created_at":"2026-07-22T10:00:00Z"
		}`))
	}))

	got, err := c.SMS.Send(context.Background(), SendSMSParams{
		PhoneNumber: "+2348012345678",
		Message:     "Your order #12345 has shipped.",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got.ID != "msg_1" || got.Status != MessageStatusPending || got.CreditCost != 1 {
		t.Errorf("unexpected response: %+v", got)
	}
}

func TestSMSSendValidatesLocally(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request should not have been sent")
	}))

	if _, err := c.SMS.Send(context.Background(), SendSMSParams{Message: "hi"}); err == nil {
		t.Error("expected error for missing PhoneNumber")
	}
	if _, err := c.SMS.Send(context.Background(), SendSMSParams{PhoneNumber: "+2348012345678"}); err == nil {
		t.Error("expected error for missing Message")
	}
	long := strings.Repeat("a", MaxMessageLength+1)
	if _, err := c.SMS.Send(context.Background(), SendSMSParams{PhoneNumber: "+2348012345678", Message: long}); err == nil {
		t.Error("expected error for over-long Message")
	}
}

func TestSMSGet(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"id":"msg_1",
			"phone_number":"+2348012345678",
			"country_code":"NG",
			"credit_cost":1,
			"status":"delivered",
			"message":"Your order #12345 has shipped.",
			"metadata":{"order_id":"12345"},
			"created_at":"2026-07-22T10:00:00Z"
		}`))
	}))

	got, err := c.SMS.Get(context.Background(), "msg_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != MessageStatusDelivered {
		t.Errorf("Status = %q", got.Status)
	}
	if got.Metadata["order_id"] != "12345" {
		t.Errorf("Metadata = %v", got.Metadata)
	}
}

func TestSMSGetNotFound(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"type":"sms_not_found","message":"SMS message not found"}}`))
	}))
	if _, err := c.SMS.Get(context.Background(), "missing"); !errors.Is(err, ErrSMSNotFound) {
		t.Fatalf("err = %v, want sms_not_found", err)
	}
}

func TestSMSSendMarketing(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if body["type"] != "marketing" || body["campaign"] != "christmas-2026" {
			t.Errorf("body = %s", raw)
		}
		w.Write([]byte(`{
			"id":"msg_2","phone_number":"+2348012345678","country_code":"NG","credit_cost":2,
			"status":"scheduled","class":"promotional","campaign_id":"cmp_1",
			"send_at":"2026-12-25T07:00:00Z","created_at":"2026-12-24T21:00:00Z"
		}`))
	}))

	got, err := c.SMS.Send(context.Background(), SendSMSParams{
		PhoneNumber: "+2348012345678",
		Message:     "Merry Christmas from Mavi School",
		Type:        SMSTypeMarketing,
		Campaign:    "christmas-2026",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got.Status != MessageStatusScheduled || got.CampaignID != "cmp_1" || got.SendAt == nil || got.Class != "promotional" {
		t.Errorf("unexpected response: %+v", got)
	}
}

func TestSMSSendBatchAndGetBatch(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/sms/send":
			raw, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(raw), `"phone_numbers":["+2348012345678","+2348012345679"]`) || strings.Contains(string(raw), `"phone_number":`) {
				t.Errorf("body = %s", raw)
			}
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"batch_id":"b1","status":"processing","total":2,"created_at":"2026-12-24T10:00:00Z"}`))
		case r.Method == "GET" && r.URL.Path == "/v1/sms/batches/b1":
			w.Write([]byte(`{"batch_id":"b1","status":"completed","total":2,"accepted":1,"failed":1,"pending":0,
				"created_at":"2026-12-24T10:00:00Z","completed_at":"2026-12-24T10:00:02Z",
				"results":[{"phone_number":"+2348012345678","status":"accepted","id":"msg_1"},
				           {"phone_number":"+2348012345679","status":"failed","error_type":"invalid_phone"}]}`))
		default:
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
	}))

	accepted, err := c.SMS.SendBatch(context.Background(), SendSMSBatchParams{
		PhoneNumbers: []string{"+2348012345678", "+2348012345679"},
		Message:      "Your order shipped.",
	})
	if err != nil || accepted.BatchID != "b1" || accepted.Total != 2 || accepted.Status != BatchStatusProcessing {
		t.Fatalf("SendBatch: %+v, %v", accepted, err)
	}
	batch, err := c.SMS.GetBatch(context.Background(), accepted.BatchID)
	if err != nil || batch.Status != BatchStatusCompleted || batch.Accepted != 1 || len(batch.Results) != 2 {
		t.Fatalf("GetBatch: %+v, %v", batch, err)
	}
	if batch.Results[1].ErrorType != "invalid_phone" || batch.CompletedAt == nil {
		t.Errorf("results: %+v", batch.Results)
	}
}

func TestSMSSendBatchValidatesLocally(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request should not have been sent")
	}))
	if _, err := c.SMS.SendBatch(context.Background(), SendSMSBatchParams{Message: "Hi"}); err == nil {
		t.Error("no numbers: want an error")
	}
	if _, err := c.SMS.SendBatch(context.Background(), SendSMSBatchParams{PhoneNumbers: []string{"+2348012345678"}}); err == nil {
		t.Error("no message: want an error")
	}
}
