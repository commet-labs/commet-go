package commet

import (
	"context"
	"fmt"
)

type GetFeatureAccessParams struct {
	CustomerID string `json:"customer_id"`
}

type ListFeatureAccessParams struct {
	CustomerID string `json:"customer_id"`
}

type FeatureAccessResource struct {
	http *httpClient
}

// Get one feature's access and current usage for a customer. To evaluate a prospective consumption, use POST /usage/check. When Commet does not answer (a 5xx, a timeout or a network error after the retries), the SDK returns FeatureAccessFallback with allowed and fallback set to true instead of failing, so an outage never blocks access.
func (r *FeatureAccessResource) Get(ctx context.Context, code string, params *GetFeatureAccessParams) (*FeatureAccess, error) {
	if params == nil {
		params = &GetFeatureAccessParams{}
	}
	query := map[string]string{}
	if params.CustomerID != "" {
		query["customer_id"] = params.CustomerID
	}
	answer, err := parseDirectResponse[FeatureAccess](r.http.get(ctx, fmt.Sprintf("/feature-access/%s", code), query))
	if isCommetUnavailable(err) {
		fallback := FeatureAccessFallback{
			Allowed:  true,
			Fallback: true,
			Code:     code,
		}
		return &FeatureAccess{Value: fallback}, nil
	}
	return answer, err
}

// List a customer's feature access and current usage.
func (r *FeatureAccessResource) List(ctx context.Context, params *ListFeatureAccessParams) (*FeatureAccessListResult, error) {
	if params == nil {
		params = &ListFeatureAccessParams{}
	}
	query := map[string]string{}
	if params.CustomerID != "" {
		query["customer_id"] = params.CustomerID
	}
	return parseDirectResponse[FeatureAccessListResult](r.http.get(ctx, "/feature-access", query))
}
