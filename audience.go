package robase

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// TemplateService groups the /v1/templates endpoints. Access it via
// Client.Templates.
type TemplateService struct {
	client *Client
}

// ContactService groups the /v1/contacts endpoints. Access it via
// Client.Contacts.
type ContactService struct {
	client *Client
}

// SegmentService groups the /v1/segments endpoints. Access it via
// Client.Segments.
type SegmentService struct {
	client *Client
}

// BroadcastService groups the /v1/broadcasts endpoints. Access it via
// Client.Broadcasts.
type BroadcastService struct {
	client *Client
}

// PageParams pages the email lists.
type PageParams struct {
	// Limit is 1 to 100. Zero uses the default of 20.
	Limit int
	// After is the ID of the last item on the page before.
	After string
}

func (p PageParams) query(path string) string {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.After != "" {
		q.Set("after", p.After)
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return path
}

// emailRef is the answer of a write.
type emailRef struct {
	ID string `json:"id"`
}

// TemplateVariable is a {{{KEY}}} slot of a template.
type TemplateVariable struct {
	Key string `json:"key"`
	// Type is "string" or "number".
	Type string `json:"type"`
	// Fallback is used when a send gives no value.
	Fallback any `json:"fallback_value,omitempty"`
}

// TemplateParams is the body of Templates.Create and Templates.Update.
// An update keeps each field that is empty.
type TemplateParams struct {
	Name string `json:"name,omitempty"`
	// Alias is a second name you can send with.
	Alias     string             `json:"alias,omitempty"`
	Subject   string             `json:"subject,omitempty"`
	HTML      string             `json:"html,omitempty"`
	Text      string             `json:"text,omitempty"`
	From      string             `json:"from,omitempty"`
	ReplyTo   []string           `json:"reply_to,omitempty"`
	Variables []TemplateVariable `json:"variables,omitempty"`
}

// Template is an email template. A list leaves the content out.
type Template struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Alias string `json:"alias"`
	// Status is "draft" or "published".
	Status      string             `json:"status"`
	Subject     string             `json:"subject"`
	HTML        string             `json:"html"`
	Text        string             `json:"text"`
	From        string             `json:"from"`
	ReplyTo     []string           `json:"reply_to"`
	Variables   []TemplateVariable `json:"variables"`
	Unpublished bool               `json:"has_unpublished_versions"`
	PublishedAt *time.Time         `json:"published_at"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

// TemplatePage is one page of templates, newest first.
type TemplatePage struct {
	HasMore bool       `json:"has_more"`
	Data    []Template `json:"data"`
}

// Create stores a draft and gives its ID. Publish it before a send.
func (s *TemplateService) Create(ctx context.Context, params TemplateParams, opts ...RequestOption) (string, error) {
	var out emailRef
	err := s.client.do(ctx, "POST", "/v1/templates", params, &out, opts...)
	return out.ID, err
}

// List returns templates, newest first.
func (s *TemplateService) List(ctx context.Context, params PageParams, opts ...RequestOption) (*TemplatePage, error) {
	var out TemplatePage
	if err := s.client.do(ctx, "GET", params.query("/v1/templates"), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get reads one template by its ID or alias.
func (s *TemplateService) Get(ctx context.Context, id string, opts ...RequestOption) (*Template, error) {
	var out Template
	if err := s.client.do(ctx, "GET", "/v1/templates/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes the draft. Sends use the published content.
func (s *TemplateService) Update(ctx context.Context, id string, params TemplateParams, opts ...RequestOption) error {
	return s.client.do(ctx, "PATCH", "/v1/templates/"+url.PathEscape(id), params, nil, opts...)
}

// Publish makes the draft the content that sends use.
func (s *TemplateService) Publish(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "POST", "/v1/templates/"+url.PathEscape(id)+"/publish", nil, nil, opts...)
}

// Duplicate copies a template into a new draft and gives its ID.
func (s *TemplateService) Duplicate(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	var out emailRef
	err := s.client.do(ctx, "POST", "/v1/templates/"+url.PathEscape(id)+"/duplicate", nil, &out, opts...)
	return out.ID, err
}

// Delete removes a template.
func (s *TemplateService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "DELETE", "/v1/templates/"+url.PathEscape(id), nil, nil, opts...)
}

// SegmentRef names a segment for a new contact.
type SegmentRef struct {
	ID string `json:"id"`
}

// ContactParams is the body of Contacts.Create and Contacts.Update.
type ContactParams struct {
	// Email is read on create only.
	Email     string `json:"email,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	// Unsubscribed stops each broadcast to the contact. Nil keeps it.
	Unsubscribed *bool `json:"unsubscribed,omitempty"`
	// Properties has 50 keys at most. A value is text, a number or a
	// bool. A nil value removes the key.
	Properties map[string]any `json:"properties,omitempty"`
	// Segments is read on create only.
	Segments []SegmentRef `json:"segments,omitempty"`
}

// Contact is one address with a name and properties. A list leaves the
// properties out.
type Contact struct {
	ID           string         `json:"id"`
	Email        string         `json:"email"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Unsubscribed bool           `json:"unsubscribed"`
	Properties   map[string]any `json:"properties"`
	CreatedAt    time.Time      `json:"created_at"`
}

// ContactPage is one page of contacts, newest first.
type ContactPage struct {
	HasMore bool      `json:"has_more"`
	Data    []Contact `json:"data"`
}

// Segment is a named group of contacts.
type Segment struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// SegmentPage is one page of segments, newest first.
type SegmentPage struct {
	HasMore bool      `json:"has_more"`
	Data    []Segment `json:"data"`
}

// Create adds a contact and gives its ID. A second create with the same
// email is refused.
func (s *ContactService) Create(ctx context.Context, params ContactParams, opts ...RequestOption) (string, error) {
	var out emailRef
	err := s.client.do(ctx, "POST", "/v1/contacts", params, &out, opts...)
	return out.ID, err
}

// ContactImport is the result of an import.
type ContactImport struct {
	Created  int `json:"created"`
	Existing int `json:"existing"`
	// Invalid holds the rows that are not valid.
	Invalid []ContactImportError `json:"invalid"`
}

// ContactImportError names one row by position, from 0.
type ContactImportError struct {
	Index  int    `json:"index"`
	Reason string `json:"reason"`
}

// Import adds 1 to 1,000 contacts. A known email is not changed.
// An empty segmentID puts the contacts in no segment.
func (s *ContactService) Import(ctx context.Context, contacts []ContactParams, segmentID string, opts ...RequestOption) (*ContactImport, error) {
	body := map[string]any{"contacts": contacts}
	if segmentID != "" {
		body["segment_id"] = segmentID
	}
	var out ContactImport
	if err := s.client.do(ctx, "POST", "/v1/contacts/import", body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns contacts, newest first.
func (s *ContactService) List(ctx context.Context, params PageParams, opts ...RequestOption) (*ContactPage, error) {
	var out ContactPage
	if err := s.client.do(ctx, "GET", params.query("/v1/contacts"), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get reads one contact by its ID or email.
func (s *ContactService) Get(ctx context.Context, idOrEmail string, opts ...RequestOption) (*Contact, error) {
	var out Contact
	if err := s.client.do(ctx, "GET", "/v1/contacts/"+url.PathEscape(idOrEmail), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes the given fields of a contact.
func (s *ContactService) Update(ctx context.Context, idOrEmail string, params ContactParams, opts ...RequestOption) error {
	return s.client.do(ctx, "PATCH", "/v1/contacts/"+url.PathEscape(idOrEmail), params, nil, opts...)
}

// Delete removes a contact.
func (s *ContactService) Delete(ctx context.Context, idOrEmail string, opts ...RequestOption) error {
	return s.client.do(ctx, "DELETE", "/v1/contacts/"+url.PathEscape(idOrEmail), nil, nil, opts...)
}

// Segments lists the segments of a contact.
func (s *ContactService) Segments(ctx context.Context, idOrEmail string, params PageParams, opts ...RequestOption) (*SegmentPage, error) {
	var out SegmentPage
	path := params.query("/v1/contacts/" + url.PathEscape(idOrEmail) + "/segments")
	if err := s.client.do(ctx, "GET", path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddToSegment puts a contact in a segment.
func (s *ContactService) AddToSegment(ctx context.Context, idOrEmail, segmentID string, opts ...RequestOption) error {
	path := "/v1/contacts/" + url.PathEscape(idOrEmail) + "/segments/" + url.PathEscape(segmentID)
	return s.client.do(ctx, "POST", path, nil, nil, opts...)
}

// RemoveFromSegment takes a contact out of a segment.
func (s *ContactService) RemoveFromSegment(ctx context.Context, idOrEmail, segmentID string, opts ...RequestOption) error {
	path := "/v1/contacts/" + url.PathEscape(idOrEmail) + "/segments/" + url.PathEscape(segmentID)
	return s.client.do(ctx, "DELETE", path, nil, nil, opts...)
}

// Create adds a segment.
func (s *SegmentService) Create(ctx context.Context, name string, opts ...RequestOption) (*Segment, error) {
	var out Segment
	if err := s.client.do(ctx, "POST", "/v1/segments", map[string]string{"name": name}, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns segments, newest first.
func (s *SegmentService) List(ctx context.Context, params PageParams, opts ...RequestOption) (*SegmentPage, error) {
	var out SegmentPage
	if err := s.client.do(ctx, "GET", params.query("/v1/segments"), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get reads one segment.
func (s *SegmentService) Get(ctx context.Context, id string, opts ...RequestOption) (*Segment, error) {
	var out Segment
	if err := s.client.do(ctx, "GET", "/v1/segments/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Rename gives a segment a new name.
func (s *SegmentService) Rename(ctx context.Context, id, name string, opts ...RequestOption) error {
	return s.client.do(ctx, "PATCH", "/v1/segments/"+url.PathEscape(id), map[string]string{"name": name}, nil, opts...)
}

// Delete removes a segment. Its contacts stay.
func (s *SegmentService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "DELETE", "/v1/segments/"+url.PathEscape(id), nil, nil, opts...)
}

// Contacts lists the contacts of a segment.
func (s *SegmentService) Contacts(ctx context.Context, id string, params PageParams, opts ...RequestOption) (*ContactPage, error) {
	var out ContactPage
	path := params.query("/v1/segments/" + url.PathEscape(id) + "/contacts")
	if err := s.client.do(ctx, "GET", path, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// BroadcastParams is the body of Broadcasts.Create and Broadcasts.Update.
// An update keeps each field that is empty.
type BroadcastParams struct {
	Name      string `json:"name,omitempty"`
	SegmentID string `json:"segment_id,omitempty"`
	// From is "Name <address>" or an address on a verified domain.
	From string `json:"from,omitempty"`
	// Subject can have {{{contact.first_name|there}}} variables.
	Subject     string   `json:"subject,omitempty"`
	ReplyTo     []string `json:"reply_to,omitempty"`
	PreviewText string   `json:"preview_text,omitempty"`
	HTML        string   `json:"html,omitempty"`
	Text        string   `json:"text,omitempty"`
	// Send starts the send with the create call. Read on create only.
	Send bool `json:"send,omitempty"`
	// ScheduledAt needs Send. It is 30 days ahead at most.
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
}

// Broadcast is one email to each contact of a segment. A list leaves the
// content and the counts out.
type Broadcast struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SegmentID string `json:"segment_id"`
	// Status is "draft", "queued", "sending", "sent" or "failed".
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	SentAt      *time.Time `json:"sent_at"`
	From        string     `json:"from"`
	Subject     string     `json:"subject"`
	ReplyTo     []string   `json:"reply_to"`
	PreviewText string     `json:"preview_text"`
	HTML        string     `json:"html"`
	Text        string     `json:"text"`
	// Recipients counts the emails made.
	Recipients int `json:"recipients"`
	// Skipped counts the contacts that got no email.
	Skipped int `json:"skipped"`
	// LastError says why a failed broadcast stopped.
	LastError string `json:"last_error"`
}

// BroadcastPage is one page of broadcasts, newest first.
type BroadcastPage struct {
	HasMore bool        `json:"has_more"`
	Data    []Broadcast `json:"data"`
}

// Create stores a draft and gives its ID. With Send it also starts the
// send.
func (s *BroadcastService) Create(ctx context.Context, params BroadcastParams, opts ...RequestOption) (string, error) {
	var out emailRef
	err := s.client.do(ctx, "POST", "/v1/broadcasts", params, &out, opts...)
	return out.ID, err
}

// List returns broadcasts, newest first.
func (s *BroadcastService) List(ctx context.Context, params PageParams, opts ...RequestOption) (*BroadcastPage, error) {
	var out BroadcastPage
	if err := s.client.do(ctx, "GET", params.query("/v1/broadcasts"), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get reads one broadcast with its status and counts.
func (s *BroadcastService) Get(ctx context.Context, id string, opts ...RequestOption) (*Broadcast, error) {
	var out Broadcast
	if err := s.client.do(ctx, "GET", "/v1/broadcasts/"+url.PathEscape(id), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update changes a draft.
func (s *BroadcastService) Update(ctx context.Context, id string, params BroadcastParams, opts ...RequestOption) error {
	return s.client.do(ctx, "PATCH", "/v1/broadcasts/"+url.PathEscape(id), params, nil, opts...)
}

// Send sends a draft or a failed broadcast now.
func (s *BroadcastService) Send(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "POST", "/v1/broadcasts/"+url.PathEscape(id)+"/send", map[string]string{}, nil, opts...)
}

// Schedule sends a draft at a time, 30 days ahead at most.
func (s *BroadcastService) Schedule(ctx context.Context, id string, at time.Time, opts ...RequestOption) error {
	body := map[string]string{"scheduled_at": at.UTC().Format(time.RFC3339)}
	return s.client.do(ctx, "POST", "/v1/broadcasts/"+url.PathEscape(id)+"/send", body, nil, opts...)
}

// Test sends the content to 1 to 3 addresses as normal emails.
// It gives the IDs of the test emails.
func (s *BroadcastService) Test(ctx context.Context, id string, to []string, opts ...RequestOption) ([]string, error) {
	var out struct {
		Data []emailRef `json:"data"`
	}
	err := s.client.do(ctx, "POST", "/v1/broadcasts/"+url.PathEscape(id)+"/test", map[string]any{"to": to}, &out, opts...)
	ids := make([]string, 0, len(out.Data))
	for _, ref := range out.Data {
		ids = append(ids, ref.ID)
	}
	return ids, err
}

// Cancel stops a broadcast that waits or is in a send.
func (s *BroadcastService) Cancel(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "POST", "/v1/broadcasts/"+url.PathEscape(id)+"/cancel", nil, nil, opts...)
}

// Duplicate copies a broadcast into a new draft and gives its ID.
func (s *BroadcastService) Duplicate(ctx context.Context, id string, opts ...RequestOption) (string, error) {
	var out emailRef
	err := s.client.do(ctx, "POST", "/v1/broadcasts/"+url.PathEscape(id)+"/duplicate", nil, &out, opts...)
	return out.ID, err
}

// Delete removes a broadcast that is not in a send.
func (s *BroadcastService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	return s.client.do(ctx, "DELETE", "/v1/broadcasts/"+url.PathEscape(id), nil, nil, opts...)
}
