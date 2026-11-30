# Portal

API version: `2026-08-27`

## GetURL

`client.Portal.GetURL(ctx, ...)`

`POST /portal/sessions` · operation `request-portal-access`

Generate a customer portal URL. Exactly one identifier (email or customerId) is required.

### Parameters

- `Email` (`string`, optional) — Required unless `customerId` is sent. Cannot be combined with `customerId`.
- `CustomerID` (`string`, optional) — Required unless `email` is sent. Cannot be combined with `email`.
- `ReturnURL` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PortalAccess`
