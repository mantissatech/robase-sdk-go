package robase

import (
	"context"
	"time"
)

// SandboxService groups the /v1/sandbox endpoints. Access it via
// Client.Sandbox. They need a test key ("robe_test_"); a live key gets
// ErrSandboxOnly.
type SandboxService struct {
	client *Client
}

// SandboxInboxParams filters Sandbox.Inbox.
type SandboxInboxParams struct {
	ListParams
	// PhoneNumber keeps messages to this E.164 number.
	PhoneNumber string
}

// SandboxMessage is a message the sandbox accepted.
type SandboxMessage struct {
	ID string `json:"id"`
	// Kind is "otp", "sms" or "whatsapp".
	Kind string `json:"kind"`
	// MessageID is the OTP or SMS id that OTP.Get or SMS.Get takes.
	MessageID   string `json:"message_id,omitempty"`
	PhoneNumber string `json:"phone_number"`
	Sender      string `json:"sender,omitempty"`
	// Body is the full text, with the OTP code.
	Body string `json:"body"`
	// Outcome is the simulated result, for example "delivered".
	Outcome   string    `json:"outcome"`
	CreatedAt time.Time `json:"created_at"`
}

// SandboxCode is on an OTP send response for a test key.
type SandboxCode struct {
	// Code is the OTP code. No phone gets a test code.
	Code string `json:"code"`
}

// Inbox lists the messages the sandbox accepted, newest first, with the
// full text. A test reads an OTP message here.
func (s *SandboxService) Inbox(ctx context.Context, params SandboxInboxParams, opts ...RequestOption) (*Page[SandboxMessage], error) {
	q := params.values()
	set(q, "phone_number", params.PhoneNumber)
	var out Page[SandboxMessage]
	if err := s.client.do(ctx, "GET", path("/v1/sandbox/inbox", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reset puts the test credits back to the start and empties the inbox. It
// returns the new balance.
func (s *SandboxService) Reset(ctx context.Context, opts ...RequestOption) (int, error) {
	var out struct {
		Credits int `json:"credits"`
	}
	if err := s.client.do(ctx, "POST", "/v1/sandbox/reset", nil, &out, opts...); err != nil {
		return 0, err
	}
	return out.Credits, nil
}
