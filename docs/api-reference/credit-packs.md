# Credit Packs

API version: `2026-08-27`

## Update

`client.CreditPacks.Update(ctx, ...)`

`PATCH /credit-packs/{id}` · operation `update-credit-pack`

Deprecated. Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.

### Parameters

- `ID` (`string`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`void`

## Delete

`client.CreditPacks.Delete(ctx, ...)`

`DELETE /credit-packs/{id}` · operation `delete-credit-pack`

Deprecated. Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.

### Parameters

- `ID` (`string`, required)

### Returns

`void`

## List

`client.CreditPacks.List(ctx, ...)`

`GET /credit-packs` · operation `list-credit-packs`

Deprecated. Always an empty list: customers buy credits by quantity at the plan's price per credit.

### Returns

`CreditPacksListResult`

## Create

`client.CreditPacks.Create(ctx, ...)`

`POST /credit-packs` · operation `create-credit-pack`

Deprecated. Credit packs no longer exist and nothing changes. Customers buy credits by quantity at the plan's price per credit.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`void`
