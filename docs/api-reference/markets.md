# Markets

API version: `2026-08-27`

## Get

`client.Markets.Get(ctx, ...)`

`GET /markets/{id}` · operation `get-market`

Deprecated. Markets are no longer available. Always returns 404.

### Parameters

- `ID` (`string`, required)

### Returns

`Market`

## Update

`client.Markets.Update(ctx, ...)`

`PATCH /markets/{id}` · operation `update-market`

Deprecated. Markets are no longer available. Always returns 410 without changing anything.

### Parameters

- `ID` (`string`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`void`

## Delete

`client.Markets.Delete(ctx, ...)`

`DELETE /markets/{id}` · operation `delete-market`

Deprecated. Markets are no longer available. Always returns 410 without changing anything.

### Parameters

- `ID` (`string`, required)

### Returns

`void`

## List

`client.Markets.List(ctx, ...)`

`GET /markets` · operation `list-markets`

Deprecated. Markets are no longer available. Always returns an empty list.

### Returns

`MarketsListResult`

## Create

`client.Markets.Create(ctx, ...)`

`POST /markets` · operation `create-market`

Deprecated. Markets are no longer available. Always returns 410 without changing anything.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`void`
