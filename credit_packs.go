package commet

import (
	"context"
	"fmt"
)

type UpdateCreditPackParams struct {
	IdempotencyKey string `json:"-"`
}

type CreateCreditPackParams struct {
	IdempotencyKey string `json:"-"`
}

type CreditPacksResource struct {
	http *httpClient
}

// Deprecated: Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.
func (r *CreditPacksResource) Update(ctx context.Context, id string, params *UpdateCreditPackParams) (*struct{}, error) {
	if params == nil {
		params = &UpdateCreditPackParams{}
	}
	return parseDirectResponse[struct{}](r.http.patch(ctx, fmt.Sprintf("/credit-packs/%s", id), map[string]any{}, params.IdempotencyKey))
}

// Deprecated: Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.
func (r *CreditPacksResource) Delete(ctx context.Context, id string) (*struct{}, error) {
	return parseDirectResponse[struct{}](r.http.delete(ctx, fmt.Sprintf("/credit-packs/%s", id), nil, ""))
}

// Deprecated: Always an empty list: customers buy credits by quantity at the plan's price per credit.
func (r *CreditPacksResource) List(ctx context.Context) (*CreditPacksListResult, error) {
	return parseDirectResponse[CreditPacksListResult](r.http.get(ctx, "/credit-packs", nil))
}

// Deprecated: Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.
func (r *CreditPacksResource) Create(ctx context.Context, params *CreateCreditPackParams) (*struct{}, error) {
	if params == nil {
		params = &CreateCreditPackParams{}
	}
	return parseDirectResponse[struct{}](r.http.post(ctx, "/credit-packs", nil, params.IdempotencyKey))
}
