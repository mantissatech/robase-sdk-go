package robase

import (
	"context"
	"errors"
	"net/url"
	"time"
)

// MessageStatus is the delivery state of a transactional SMS.
type MessageStatus string

const (
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusFailed    MessageStatus = "failed"
	// MessageStatusScheduled is a marketing SMS that waits for sending hours.
	MessageStatusScheduled MessageStatus = "scheduled"
)

// SMSType says how an SMS is sent.
type SMSType string

const (
	// SMSTypeTransactional is an alert or an update. It is the default.
	SMSTypeTransactional SMSType = "transactional"
	// SMSTypeMarketing is an offer, a greeting or a newsletter.
	// Robase sends it as a campaign.
	SMSTypeMarketing SMSType = "marketing"
)

// MaxBatchNumbers is the most phone numbers in one batch.
const MaxBatchNumbers = 1000

// MaxMessageLength is the longest message body the API accepts.
const MaxMessageLength = 918

// SMSService groups the /v1/sms endpoints. Access it via Client.SMS.
type SMSService struct {
	client *Client
}

// SendSMSParams is the request body for SMS.Send.
type SendSMSParams struct {
	// PhoneNumber is the destination in E.164 format. Required.
	PhoneNumber string `json:"phone_number"`
	// Message is the body, at most MaxMessageLength characters. Required.
	Message string `json:"message"`
	// Metadata is arbitrary data stored with the message and echoed back by Get.
	Metadata map[string]any `json:"metadata,omitempty"`
	// SenderID is one of your approved sender IDs for the country of the
	// number. Leave it empty to use the workspace default.
	SenderID string `json:"sender_id,omitempty"`
	// Type is transactional (default) or marketing.
	Type SMSType `json:"type,omitempty"`
	// Campaign names the campaign of a marketing SMS.
	Campaign string `json:"campaign,omitempty"`
	// Redirect set to false keeps marketing text out of a campaign.
	Redirect *bool `json:"redirect,omitempty"`
}

// SendSMSResponse is returned by SMS.Send.
type SendSMSResponse struct {
	// ID identifies the message. Pass it to Get.
	ID string `json:"id"`
	// PhoneNumber is the destination.
	PhoneNumber string `json:"phone_number"`
	// CountryCode is the ISO 3166-1 alpha-2 code derived from the number.
	CountryCode string `json:"country_code"`
	// SenderID is the sender name on the first attempt.
	SenderID string `json:"sender_id,omitempty"`
	// CreditCost is the number of credits the send consumed.
	CreditCost int `json:"credit_cost"`
	// Status is always "pending" here; it transitions asynchronously.
	Status MessageStatus `json:"status"`
	// CreatedAt is when the message was accepted.
	CreatedAt time.Time `json:"created_at"`
	// Class is "promotional" on a marketing SMS.
	Class string `json:"class,omitempty"`
	// CampaignID is the campaign a marketing SMS joined.
	CampaignID string `json:"campaign_id,omitempty"`
	// Redirected is true when Robase sent marketing text as a campaign.
	Redirected bool `json:"redirected,omitempty"`
	// SendAt is set with the status scheduled.
	SendAt *time.Time `json:"send_at,omitempty"`
}

// SendSMSBatchParams is the request body for SMS.SendBatch.
type SendSMSBatchParams struct {
	// PhoneNumbers are the destinations in E.164 format, 1 to MaxBatchNumbers.
	PhoneNumbers []string `json:"phone_numbers"`
	// Message is the body all numbers get. Required.
	Message  string         `json:"message"`
	Metadata map[string]any `json:"metadata,omitempty"`
	Type     SMSType        `json:"type,omitempty"`
	Campaign string         `json:"campaign,omitempty"`
	Redirect *bool          `json:"redirect,omitempty"`
}

// BatchStatus is the state of a batch.
type BatchStatus string

const (
	BatchStatusProcessing BatchStatus = "processing"
	BatchStatusCompleted  BatchStatus = "completed"
)

// SMSBatchAccepted is returned by SMS.SendBatch.
type SMSBatchAccepted struct {
	// BatchID identifies the batch. Pass it to GetBatch.
	BatchID string      `json:"batch_id"`
	Status  BatchStatus `json:"status"`
	// Total counts the numbers, with repeats removed.
	Total     int       `json:"total"`
	CreatedAt time.Time `json:"created_at"`
}

// SMSBatchResult is the result for one number of a batch.
type SMSBatchResult struct {
	PhoneNumber string `json:"phone_number"`
	// Status is pending, accepted or failed.
	Status string `json:"status"`
	// ID is the SMS of an accepted number.
	ID string `json:"id,omitempty"`
	// ErrorType says why a number failed.
	ErrorType string `json:"error_type,omitempty"`
}

// SMSBatch is returned by SMS.GetBatch.
type SMSBatch struct {
	BatchID     string           `json:"batch_id"`
	Status      BatchStatus      `json:"status"`
	Total       int              `json:"total"`
	Accepted    int              `json:"accepted"`
	Failed      int              `json:"failed"`
	Pending     int              `json:"pending"`
	CreatedAt   time.Time        `json:"created_at"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`
	Results     []SMSBatchResult `json:"results"`
}

// Message is the full record returned by SMS.Get.
type Message struct {
	ID          string         `json:"id"`
	PhoneNumber string         `json:"phone_number"`
	CountryCode string         `json:"country_code"`
	Message     string         `json:"message"`
	CreditCost  int            `json:"credit_cost"`
	SenderID    string         `json:"sender_id,omitempty"`
	Status      MessageStatus  `json:"status"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	Class       string         `json:"class,omitempty"`
	CampaignID  string         `json:"campaign_id,omitempty"`
	Redirected  bool           `json:"redirected,omitempty"`
	SendAt      *time.Time     `json:"send_at,omitempty"`
}

// Send queues a transactional SMS. It uses the same routing, billing and
// provider failover as OTPs. Delivery is asynchronous — subscribe to the
// sms.delivered and sms.failed webhooks to learn the outcome.
//
// If anti-spam is enabled for the workspace and blocks the message, the returned
// error matches ErrSpamDetected and its Detail holds the score, category and reason.
func (s *SMSService) Send(ctx context.Context, params SendSMSParams, opts ...RequestOption) (*SendSMSResponse, error) {
	if params.PhoneNumber == "" {
		return nil, errors.New("robase: PhoneNumber is required")
	}
	if params.Message == "" {
		return nil, errors.New("robase: Message is required")
	}
	if len(params.Message) > MaxMessageLength {
		return nil, errors.New("robase: Message must be at most 918 characters")
	}
	var out SendSMSResponse
	if err := s.client.do(ctx, "POST", "/v1/sms/send", params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get retrieves the current state of a transactional SMS.
func (s *SMSService) Get(ctx context.Context, id string, opts ...RequestOption) (*Message, error) {
	if id == "" {
		return nil, errors.New("robase: id is required")
	}
	var out Message
	if err := s.client.do(ctx, "GET", "/v1/sms/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendBatch sends one message to many numbers. Each number becomes one SMS
// with its own ID, price and webhooks. Read the result with GetBatch, or
// subscribe to the sms.batch.completed webhook.
func (s *SMSService) SendBatch(ctx context.Context, params SendSMSBatchParams, opts ...RequestOption) (*SMSBatchAccepted, error) {
	if len(params.PhoneNumbers) == 0 || len(params.PhoneNumbers) > MaxBatchNumbers {
		return nil, errors.New("robase: PhoneNumbers needs 1 to 1000 numbers")
	}
	if params.Message == "" {
		return nil, errors.New("robase: Message is required")
	}
	var out SMSBatchAccepted
	if err := s.client.do(ctx, "POST", "/v1/sms/send", params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBatch retrieves the state of a batch and the result of each number.
func (s *SMSService) GetBatch(ctx context.Context, batchID string, opts ...RequestOption) (*SMSBatch, error) {
	if batchID == "" {
		return nil, errors.New("robase: batchID is required")
	}
	var out SMSBatch
	if err := s.client.do(ctx, "GET", "/v1/sms/batches/"+url.PathEscape(batchID), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
