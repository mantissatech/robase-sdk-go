package robase

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// EmailService groups the /v1/emails endpoints. Access it via Client.Emails.
type EmailService struct {
	client *Client
}

// DomainService groups the /v1/domains endpoints. Access it via
// Client.Domains.
type DomainService struct {
	client *Client
}

// EmailTag is a custom tag on an email.
type EmailTag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// EmailAttachment is a file on an email.
type EmailAttachment struct {
	Filename string `json:"filename"`
	// Content is the file bytes. The SDK sends them as base64.
	Content     []byte `json:"content"`
	ContentType string `json:"content_type,omitempty"`
	// ContentID shows an image in the HTML with "cid:".
	ContentID string `json:"content_id,omitempty"`
}

// EmailTemplateRef names a published template for a send.
type EmailTemplateRef struct {
	// ID is the template ID or its alias.
	ID string `json:"id"`
	// Variables has a value, text or a number, for each variable.
	Variables map[string]any `json:"variables,omitempty"`
}

// SendEmailParams is the body of Emails.Send. Set HTML, Text or both, or
// set Template.
type SendEmailParams struct {
	// From is "Name <address>" or an address on a verified domain.
	// With a template it can be empty.
	From string `json:"from,omitempty"`
	// To has 1 to 50 addresses.
	To []string `json:"to"`
	// Subject can be empty with a template.
	Subject string `json:"subject,omitempty"`
	// Template gives the subject and the content.
	Template *EmailTemplateRef `json:"template,omitempty"`
	HTML     string            `json:"html,omitempty"`
	Text     string            `json:"text,omitempty"`
	Cc       []string          `json:"cc,omitempty"`
	Bcc      []string          `json:"bcc,omitempty"`
	ReplyTo  []string          `json:"reply_to,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Tags     []EmailTag        `json:"tags,omitempty"`
	// Attachments has 20 files and 10 MB at most. Not allowed in a batch.
	Attachments []EmailAttachment `json:"attachments,omitempty"`
	// ScheduledAt sends later, 30 days ahead at most. Not allowed in a
	// batch or with attachments.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// SentEmail is the answer to a send.
type SentEmail struct {
	ID string `json:"id"`
}

// Email is an email as the API stores it.
type Email struct {
	ID      string            `json:"id"`
	From    string            `json:"from"`
	To      []string          `json:"to"`
	Cc      []string          `json:"cc"`
	Bcc     []string          `json:"bcc"`
	ReplyTo []string          `json:"reply_to"`
	Subject string            `json:"subject"`
	HTML    *string           `json:"html"`
	Text    *string           `json:"text"`
	Headers map[string]string `json:"headers,omitempty"`
	Tags    []EmailTag        `json:"tags"`
	// LastEvent is "scheduled", "queued", "sent", "delivered",
	// "delivery_delayed", "bounced", "complained", "failed", "suppressed"
	// or "canceled".
	LastEvent string `json:"last_event"`
	// ScheduledAt is nil for an email with no wait.
	ScheduledAt *time.Time `json:"scheduled_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// EmailPage is one page of emails, newest first.
type EmailPage struct {
	Data    []Email `json:"data"`
	HasMore bool    `json:"has_more"`
}

// ListEmailsParams pages Emails.List.
type ListEmailsParams struct {
	// Limit is 1 to 100. Zero means the default of 20.
	Limit int
	// After is the ID of the last email on the page before.
	After string
}

// DomainRecord is a DNS record to add for a domain.
type DomainRecord struct {
	Record   string `json:"record"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Value    string `json:"value"`
	TTL      string `json:"ttl"`
	Priority *int   `json:"priority,omitempty"`
	Status   string `json:"status"`
}

// Domain is a sending domain.
type Domain struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Status is "not_started", "pending", "verified", "failed" or
	// "temporary_failure".
	Status    string    `json:"status"`
	Region    string    `json:"region"`
	CreatedAt time.Time `json:"created_at"`
	// Records is set on Create, Get and Verify.
	Records []DomainRecord `json:"records,omitempty"`
}

// Send sends one email.
func (s *EmailService) Send(ctx context.Context, params SendEmailParams, opts ...RequestOption) (*SentEmail, error) {
	var out SentEmail
	if err := s.client.do(ctx, "POST", "/v1/emails", params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendBatch sends 1 to 100 emails. The IDs come back in the same order.
func (s *EmailService) SendBatch(ctx context.Context, emails []SendEmailParams, opts ...RequestOption) ([]SentEmail, error) {
	var out struct {
		Data []SentEmail `json:"data"`
	}
	if err := s.client.do(ctx, "POST", "/v1/emails/batch", emails, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Get reads one email and its last event.
func (s *EmailService) Get(ctx context.Context, id string, opts ...RequestOption) (*Email, error) {
	var out Email
	if err := s.client.do(ctx, "GET", "/v1/emails/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reschedule moves a scheduled email to a new time.
func (s *EmailService) Reschedule(ctx context.Context, id string, at time.Time, opts ...RequestOption) error {
	body := map[string]string{"scheduled_at": at.UTC().Format(time.RFC3339)}
	return s.client.do(ctx, "PATCH", "/v1/emails/"+url.PathEscape(id), body, nil, opts...)
}

// Cancel stops a scheduled email. The credits are refunded.
func (s *EmailService) Cancel(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "POST", "/v1/emails/"+url.PathEscape(id)+"/cancel", nil, nil, opts...)
}

// List returns emails, newest first.
func (s *EmailService) List(ctx context.Context, params ListEmailsParams, opts ...RequestOption) (*EmailPage, error) {
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.After != "" {
		q.Set("after", params.After)
	}
	path := "/v1/emails"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out EmailPage
	if err := s.client.do(ctx, "GET", path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create adds a domain. The answer has the DNS records to add.
func (s *DomainService) Create(ctx context.Context, name string, opts ...RequestOption) (*Domain, error) {
	var out Domain
	body := map[string]string{"name": name}
	if err := s.client.do(ctx, "POST", "/v1/domains", body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns the domains of the workspace.
func (s *DomainService) List(ctx context.Context, opts ...RequestOption) ([]Domain, error) {
	var out struct {
		Data []Domain `json:"data"`
	}
	if err := s.client.do(ctx, "GET", "/v1/domains", nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Get reads one domain and its DNS records.
func (s *DomainService) Get(ctx context.Context, id string, opts ...RequestOption) (*Domain, error) {
	var out Domain
	if err := s.client.do(ctx, "GET", "/v1/domains/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Verify checks the DNS records now.
func (s *DomainService) Verify(ctx context.Context, id string, opts ...RequestOption) (*Domain, error) {
	var out Domain
	if err := s.client.do(ctx, "POST", "/v1/domains/"+url.PathEscape(id)+"/verify", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes a domain.
func (s *DomainService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "DELETE", "/v1/domains/"+url.PathEscape(id), nil, nil, opts...)
}
