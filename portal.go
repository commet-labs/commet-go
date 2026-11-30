package commet

import "context"

type RequestPortalAccessParams struct {
	Email          *string `json:"email,omitempty"`
	CustomerID     *string `json:"customer_id,omitempty"`
	ReturnURL      *string `json:"return_url,omitempty"`
	IdempotencyKey string  `json:"-"`
}

type PortalResource struct {
	http *httpClient
}

// Generate a customer portal URL. Exactly one identifier (email or customerId) is required.
func (r *PortalResource) GetURL(ctx context.Context, params *RequestPortalAccessParams) (*PortalAccess, error) {
	if params == nil {
		params = &RequestPortalAccessParams{}
	}
	body := buildBody(map[string]any{
		"email":       params.Email,
		"customer_id": params.CustomerID,
		"return_url":  params.ReturnURL,
	})
	return parseDirectResponse[PortalAccess](r.http.post(ctx, "/portal/sessions", body, params.IdempotencyKey))
}
