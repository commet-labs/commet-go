package commet

import (
	"context"
	"fmt"
)

type UpdateMarketParams struct {
	IdempotencyKey string `json:"-"`
}

type CreateMarketParams struct {
	IdempotencyKey string `json:"-"`
}

type MarketsResource struct {
	http *httpClient
}

// Deprecated: Markets are no longer available. Always returns 404.
func (r *MarketsResource) Get(ctx context.Context, id string) (*Market, error) {
	return parseDirectResponse[Market](r.http.get(ctx, fmt.Sprintf("/markets/%s", id), nil))
}

// Deprecated: Markets are no longer available. Always returns 410 without changing anything.
func (r *MarketsResource) Update(ctx context.Context, id string, params *UpdateMarketParams) (*struct{}, error) {
	if params == nil {
		params = &UpdateMarketParams{}
	}
	return parseDirectResponse[struct{}](r.http.patch(ctx, fmt.Sprintf("/markets/%s", id), map[string]any{}, params.IdempotencyKey))
}

// Deprecated: Markets are no longer available. Always returns 410 without changing anything.
func (r *MarketsResource) Delete(ctx context.Context, id string) (*struct{}, error) {
	return parseDirectResponse[struct{}](r.http.delete(ctx, fmt.Sprintf("/markets/%s", id), nil, ""))
}

// Deprecated: Markets are no longer available. Always returns an empty list.
func (r *MarketsResource) List(ctx context.Context) (*MarketsListResult, error) {
	return parseDirectResponse[MarketsListResult](r.http.get(ctx, "/markets", nil))
}

// Deprecated: Markets are no longer available. Always returns 410 without changing anything.
func (r *MarketsResource) Create(ctx context.Context, params *CreateMarketParams) (*struct{}, error) {
	if params == nil {
		params = &CreateMarketParams{}
	}
	return parseDirectResponse[struct{}](r.http.post(ctx, "/markets", nil, params.IdempotencyKey))
}
