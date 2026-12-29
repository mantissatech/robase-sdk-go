package robase

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"
)

// ListParams holds the paging and time filters of the list endpoints.
// Zero values do not filter.
type ListParams struct {
	// From keeps rows created at or after this time.
	From time.Time
	// To keeps rows created before this time.
	To time.Time
	// Limit is 1 to 100.
	Limit  int
	Offset int
}

func (p ListParams) values() url.Values {
	q := url.Values{}
	if !p.From.IsZero() {
		q.Set("from", p.From.UTC().Format(time.RFC3339))
	}
	if !p.To.IsZero() {
		q.Set("to", p.To.UTC().Format(time.RFC3339))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	return q
}

// set adds a value that is not empty.
func set(q url.Values, name, value string) {
	if value != "" {
		q.Set(name, value)
	}
}

// path joins a path and its query.
func path(base string, q url.Values) string {
	if len(q) == 0 {
		return base
	}
	return base + "?" + q.Encode()
}

// Page is one page of a list endpoint.
type Page[T any] struct {
	Data   []T `json:"data"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// RequestsService groups the /v1/requests endpoints: the API requests of
// the workspace. Access it via Client.Requests.
type RequestsService struct {
	client *Client
}

// ListRequestsParams filters Requests.List.
type ListRequestsParams struct {
	ListParams
	// Status is "2xx", "3xx", "4xx", "5xx", "error" (4xx and 5xx) or one
	// status code.
	Status string
	// Method is an HTTP method, for example "POST".
	Method string
	// Path keeps requests whose path starts with this value.
	Path string
}

// APIRequest is one API request.
type APIRequest struct {
	// ID is the Robase-Request-Id value.
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Query     string    `json:"query,omitempty"`
	Status    int       `json:"status"`
	// ErrorType is error.type of the response. Empty when the request passed.
	ErrorType  string `json:"error_type,omitempty"`
	APIKeyID   string `json:"api_key_id,omitempty"`
	IP         string `json:"ip,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
	DurationMS int64  `json:"duration_ms"`

	// The fields below are set by Get only. Secrets, phone numbers and
	// message text show as "[masked]".
	RequestHeaders        map[string]string `json:"request_headers,omitempty"`
	RequestBody           string            `json:"request_body,omitempty"`
	RequestBodyTruncated  bool              `json:"request_body_truncated,omitempty"`
	ResponseHeaders       map[string]string `json:"response_headers,omitempty"`
	ResponseBody          string            `json:"response_body,omitempty"`
	ResponseBodyTruncated bool              `json:"response_body_truncated,omitempty"`
}

// List returns API requests, newest first. A request that passed stays for
// 7 days. A refused request stays for 30 days. The list has no bodies.
func (s *RequestsService) List(ctx context.Context, params ListRequestsParams, opts ...RequestOption) (*Page[APIRequest], error) {
	q := params.values()
	set(q, "status", params.Status)
	set(q, "method", params.Method)
	set(q, "path", params.Path)
	var out Page[APIRequest]
	if err := s.client.do(ctx, "GET", path("/v1/requests", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one request with its headers and bodies. id is the
// Robase-Request-Id response header.
func (s *RequestsService) Get(ctx context.Context, id string, opts ...RequestOption) (*APIRequest, error) {
	if id == "" {
		return nil, errors.New("robase: id is required")
	}
	var out APIRequest
	if err := s.client.do(ctx, "GET", "/v1/requests/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// EventsService groups the /v1/events endpoints: the webhook events Robase
// sent. Access it via Client.Events.
type EventsService struct {
	client *Client
}

// EventStatus is the delivery state of a webhook event.
type EventStatus string

const (
	EventPending   EventStatus = "pending"
	EventDelivered EventStatus = "delivered"
	EventFailed    EventStatus = "failed"
)

// ListEventsParams filters Events.List.
type ListEventsParams struct {
	ListParams
	Status EventStatus
	// Type is an event type, for example "sms.delivered".
	Type string
}

// EventAttempt is one attempt to deliver a webhook event.
type EventAttempt struct {
	Attempt int `json:"attempt"`
	// Trigger is "auto" for the queue and "retry" for a replay.
	Trigger string `json:"trigger"`
	// StatusCode is 0 when no HTTP answer came back.
	StatusCode int       `json:"status_code"`
	Error      string    `json:"error,omitempty"`
	DurationMS int64     `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

// EventDelivery is one webhook event Robase sent.
type EventDelivery struct {
	// ID is the X-Robase-Delivery-Id value.
	ID string `json:"id"`
	// Type is the event type, for example "sms.delivered".
	Type   string      `json:"type"`
	Status EventStatus `json:"status"`
	// StatusCode is the last HTTP status of the endpoint.
	StatusCode   *int       `json:"status_code,omitempty"`
	URL          string     `json:"url"`
	AttemptCount int        `json:"attempt_count"`
	LastError    *string    `json:"last_error,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`

	// The fields below are set by Get only.
	// RequestBody is the body Robase signed.
	RequestBody string `json:"request_body,omitempty"`
	// Signature is the X-Robase-Signature value.
	Signature string `json:"signature,omitempty"`
	// ResponseBody is the answer of the endpoint.
	ResponseBody string         `json:"response_body,omitempty"`
	Attempts     []EventAttempt `json:"attempts,omitempty"`
}

// ReplayResult is returned by Events.Replay.
type ReplayResult struct {
	ID     string      `json:"id"`
	Type   string      `json:"type"`
	Status EventStatus `json:"status"`
}

// List returns webhook events, newest first.
func (s *EventsService) List(ctx context.Context, params ListEventsParams, opts ...RequestOption) (*Page[EventDelivery], error) {
	q := params.values()
	set(q, "status", string(params.Status))
	set(q, "type", params.Type)
	var out Page[EventDelivery]
	if err := s.client.do(ctx, "GET", path("/v1/events", q), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one event with the signed body and each attempt. id is the
// X-Robase-Delivery-Id header of the webhook.
func (s *EventsService) Get(ctx context.Context, id string, opts ...RequestOption) (*EventDelivery, error) {
	if id == "" {
		return nil, errors.New("robase: id is required")
	}
	var out EventDelivery
	if err := s.client.do(ctx, "GET", "/v1/events/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Replay sends the stored payload again, to the endpoint URL saved now. The
// webhook has the same delivery ID and X-Robase-Replay: true. It needs a
// full API key.
func (s *EventsService) Replay(ctx context.Context, id string, opts ...RequestOption) (*ReplayResult, error) {
	if id == "" {
		return nil, errors.New("robase: id is required")
	}
	var out ReplayResult
	if err := s.client.do(ctx, "POST", "/v1/events/"+url.PathEscape(id)+"/replay", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
