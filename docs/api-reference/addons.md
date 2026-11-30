# Addons

API version: `2026-08-27`

## ListActive

`client.Addons.ListActive(ctx, ...)`

`GET /active-addons` · operation `list-active-addons`

List all active add-ons for a customer's subscription.

### Parameters

- `CustomerID` (`string`, required)

### Returns

`AddonsListActiveResult`

## Get

`client.Addons.Get(ctx, ...)`

`GET /addons/{id}` · operation `get-addon`

Retrieve an add-on by its public ID or slug.

### Parameters

- `ID` (`string`, required)

### Returns

`Addon`

## Update

`client.Addons.Update(ctx, ...)`

`PATCH /addons/{id}` · operation `update-addon`

Update an add-on's name, description, pricing, or the plans that sell it.

### Parameters

- `ID` (`string`, required)
- `Name` (`string`, optional)
- `Description` (`string`, optional)
- `BasePrice` (`int`, optional)
- `IncludedUnits` (`int`, optional) — Only on a metered add-on.
- `OverageRate` (`int`, optional) — Only on a metered or balance add-on.
- `PlanIds` (`[]string`, optional) — Plans that sell the add-on, replacing the current ones. Empty means every plan; omitted keeps them. Removing a plan is rejected with addon_has_activations while a subscription of that plan has the add-on active. Each entry is a plan ID (`pln_…`) or a plan code.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Addon`

## Delete

`client.Addons.Delete(ctx, ...)`

`DELETE /addons/{id}` · operation `delete-addon`

Soft-delete an add-on. Fails if the add-on has active subscriptions.

### Parameters

- `ID` (`string`, required)

### Returns

`DeletedObject`

## List

`client.Addons.List(ctx, ...)`

`GET /addons` · operation `list-addons`

List all add-ons with cursor-based pagination.

### Parameters

- `Cursor` (`string`, optional)
- `Limit` (`int`, optional)

### Returns

`AddonsListResult`

## Create

`client.Addons.Create(ctx, ...)`

`POST /addons` · operation `create-addon`

Create a new add-on linked to a feature. Each feature can only be assigned to one add-on.

### Parameters

- `ConsumptionModel` (`string`, required)
- `Name` (`string`, required)
- `Description` (`string`, optional)
- `BasePrice` (`int`, required)
- `FeatureID` (`string`, required)
- `PlanIds` (`[]string`, optional) — Plans that sell the add-on. Omitted or empty, every plan sells it. Plans created later sell it too. Each entry is a plan ID (`pln_…`) or a plan code.
- `IncludedUnits` (`int`, optional) — Required when `consumptionModel` is `metered`. Only when `consumptionModel` is `metered`.
- `OverageRate` (`int`, optional) — Required when `consumptionModel` is `metered` or `balance`. Only when `consumptionModel` is `metered` or `balance`.
- `CreditCost` (`int`, optional) — Required when `consumptionModel` is `credits`. Only when `consumptionModel` is `credits`.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Addon`
