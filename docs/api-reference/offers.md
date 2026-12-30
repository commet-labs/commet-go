# Offers

API version: `2026-08-27`

## Get

`client.Offers.Get(ctx, ...)`

`GET /offers/{id}` · operation `get-offer`

Retrieve reusable offer terms by public ID.

### Parameters

- `ID` (`string`, required)

### Returns

`Offer`

## Update

`client.Offers.Update(ctx, ...)`

`PATCH /offers/{id}` · operation `update-offer`

Update an offer. Prices, benefits, phase order and durations can change until a checkout or subscription first uses the offer, before any payment; a promo code on a new subscription counts once the customer opens the checkout, and a prepayment once it is paid. After that they stay locked, even if the offer is paused or the checkout is abandoned. Include all published prices unchanged when adding missing currencies to a used offer. Replacing or omitting locked terms returns 409 offer_terms_locked. Create another offer for different terms. Accepted applications keep their original terms.

### Parameters

- `ID` (`string`, required)
- `Name` (`string`, required)
- `Phases` (`[]UpdateOfferParamsPhasesItem`, required)
- `Metadata` (`map[string]any`, optional)
- `StartsAt` (`string | null`, optional)
- `EndsAt` (`string | null`, optional) — After `startsAt`.
- `Active` (`bool`, optional)
- `PlanIds` (`[]string`, optional) — Plans the offer is limited to: it cannot be applied to a subscription on another plan, and an applied offer ends when the subscriber changes to one. An empty list removes the limit. Omit to keep the current limit. Each entry is a plan ID (`pln_…`) or a plan code.
- `BillingInterval` (`string | null`, optional) — Billing interval the offer is limited to: it cannot be applied to a subscription on another interval, and an applied offer ends when the subscriber changes to one. Null removes the limit. Omit to keep the current limit.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Offer`

## Delete

`client.Offers.Delete(ctx, ...)`

`DELETE /offers/{id}` · operation `delete-offer`

Soft-delete an Offer. Existing applications and their accepted terms remain available for billing and audit.

### Parameters

- `ID` (`string`, required)

### Returns

`DeletedOffer`

## List

`client.Offers.List(ctx, ...)`

`GET /offers` · operation `list-offers`

List reusable offer terms. Offers are independent from plans, prices, eligibility, and distribution channels.

### Parameters

- `Cursor` (`string`, optional)
- `Limit` (`int`, optional)
- `Active` (`bool`, optional)

### Returns

`OffersListResult`

## Create

`client.Offers.Create(ctx, ...)`

`POST /offers` · operation `create-offer`

Create reusable offer terms. An offer applies to any plan and billing interval unless `planIds` or `billingInterval` limit it. Terms can change until a checkout or subscription first uses the offer.

### Parameters

- `Name` (`string`, required)
- `Phases` (`[]CreateOfferParamsPhasesItem`, required)
- `Metadata` (`map[string]any`, optional)
- `StartsAt` (`string | null`, optional)
- `EndsAt` (`string | null`, optional) — After `startsAt`.
- `Active` (`bool`, optional)
- `PlanIds` (`[]string`, optional) — Plans the offer is limited to: it cannot be applied to a subscription on another plan, and an applied offer ends when the subscriber changes to one. An empty list removes the limit. Omit to keep the current limit. Each entry is a plan ID (`pln_…`) or a plan code.
- `BillingInterval` (`string | null`, optional) — Billing interval the offer is limited to: it cannot be applied to a subscription on another interval, and an applied offer ends when the subscriber changes to one. Null removes the limit. Omit to keep the current limit.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Offer`
