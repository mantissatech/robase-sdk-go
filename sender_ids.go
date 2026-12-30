package robase

import "context"

// SenderIDService groups the /v1/sender-ids endpoint. Access it via
// Client.SenderIDs.
type SenderIDService struct {
	client *Client
}

// SenderID is an approved sender ID of the workspace.
type SenderID struct {
	SenderID string `json:"sender_id"`
	// CountryCode is the ISO 3166-1 alpha-2 code the name is approved for.
	CountryCode string `json:"country_code"`
	// Traffic is "transactional", "marketing" or "both". A "marketing" name
	// is for marketing SMS only.
	Traffic string `json:"traffic"`
	// Default is true for the name used when a request has no SenderID.
	Default bool `json:"default"`
	// Networks is for Nigeria only. The keys are "mtn", "airtel", "glo" and
	// "9mobile". The values are "approved", "pending" or "rejected".
	Networks map[string]string `json:"networks,omitempty"`
}

// List returns the approved sender IDs. Put one in SendSMSParams.SenderID
// or SendOTPParams.SenderID.
func (s *SenderIDService) List(ctx context.Context, opts ...RequestOption) ([]SenderID, error) {
	var out struct {
		Data []SenderID `json:"data"`
	}
	if err := s.client.do(ctx, "GET", "/v1/sender-ids", nil, &out, opts...); err != nil {
		return nil, err
	}
	return out.Data, nil
}
