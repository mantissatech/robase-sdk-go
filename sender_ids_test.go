package robase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestSenderIDsList(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/sender-ids" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"data":[{"sender_id":"MAVIPAY","country_code":"NG","traffic":"both","default":true,"networks":{"mtn":"approved","glo":"pending"}}]}`))
	}))

	got, err := c.SenderIDs.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 || got[0].SenderID != "MAVIPAY" || !got[0].Default || got[0].Networks["glo"] != "pending" {
		t.Errorf("unexpected list: %+v", got)
	}
}

func TestSendCarriesSenderID(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		if body["sender_id"] != "MAVIPAY" {
			t.Errorf("sender_id = %v", body["sender_id"])
		}
		w.Write([]byte(`{"id":"x","sender_id":"MAVIPAY","status":"pending","created_at":"2026-12-30T10:00:00Z","expires_at":"2026-12-30T10:10:00Z"}`))
	}))

	msg, err := c.SMS.Send(context.Background(), SendSMSParams{
		PhoneNumber: "+2348012345678", Message: "Your order shipped.", SenderID: "MAVIPAY",
	})
	if err != nil || msg.SenderID != "MAVIPAY" {
		t.Errorf("SMS: %+v, %v", msg, err)
	}
	otp, err := c.OTP.Send(context.Background(), SendOTPParams{PhoneNumber: "+2348012345678", SenderID: "MAVIPAY"})
	if err != nil || otp.SenderID != "MAVIPAY" {
		t.Errorf("OTP: %+v, %v", otp, err)
	}
}

func TestSendOmitsEmptySenderID(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, ok := body["sender_id"]; ok {
			t.Error("sender_id sent for an empty SenderID")
		}
		w.Write([]byte(`{"id":"x","status":"pending","created_at":"2026-12-30T10:00:00Z"}`))
	}))
	if _, err := c.SMS.Send(context.Background(), SendSMSParams{PhoneNumber: "+2348012345678", Message: "Hi"}); err != nil {
		t.Fatalf("Send: %v", err)
	}
}

func TestSenderIDNotApproved(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":{"type":"sender_id_not_approved","message":"Sender ID is not approved for this country."}}`))
	}))
	_, err := c.SMS.Send(context.Background(), SendSMSParams{PhoneNumber: "+2348012345678", Message: "Hi", SenderID: "NOPE"})
	if !errors.Is(err, ErrSenderIDNotApproved) {
		t.Errorf("err = %v, want ErrSenderIDNotApproved", err)
	}
}
