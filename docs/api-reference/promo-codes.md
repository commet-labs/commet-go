# Promo Codes

API version: `2026-08-27`

## Get

`client.PromoCodes.Get(ctx, ...)`

`GET /promo-codes/{id}` · operation `get-promo-code`

Retrieve a promo code by its public ID or by the code customers enter, in any letter case.

### Parameters

- `ID` (`string`, required)

### Returns

`PromoCode`

## Update

`client.PromoCodes.Update(ctx, ...)`

`PATCH /promo-codes/{id}` · operation `update-promo-code`

Update a promo code's billing interval, redemption limits, expiration, active status, or plan restrictions.

### Parameters

- `ID` (`string`, required)
- `BillingInterval` (`string | null`, optional)
- `MaxRedemptions` (`int | null`, optional)
- `ExpiresAt` (`string | null`, optional)
- `Active` (`bool`, optional)
- `PlanIds` (`[]string`, optional) — Each entry is a plan ID (`pln_…`) or a plan code.
- `FirstPurchaseOnly` (`bool`, optional) — Whether the code only applies to a customer's first purchase: one with no paid invoice above zero and no paid subscription.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PromoCode`

## List

`client.PromoCodes.List(ctx, ...)`

`GET /promo-codes` · operation `list-promo-codes`

List promo codes with cursor-based pagination.

### Parameters

- `Cursor` (`string`, optional)
- `Limit` (`int`, optional)

### Returns

`PromoCodesListResult`

## Create

`client.PromoCodes.Create(ctx, ...)`

`POST /promo-codes` · operation `create-promo-code`

Create a distribution code for an existing Offer with one or more sequential discount phases. The code owns redemption restrictions.

### Parameters

- `Code` (`string`, required)
- `OfferID` (`string`, required)
- `BillingInterval` (`string | null`, optional)
- `MaxRedemptions` (`int`, optional)
- `ExpiresAt` (`string`, optional)
- `PlanIds` (`[]string`, optional) — Each entry is a plan ID (`pln_…`) or a plan code.
- `FirstPurchaseOnly` (`bool`, optional) — Whether the code only applies to a customer's first purchase: one with no paid invoice above zero and no paid subscription. Defaults to false.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PromoCode`
