# Usage

API version: `2026-08-27`

## Check

`client.Usage.Check(ctx, ...)`

`POST /usage/check` · operation `check-usage-availability`

Check if a customer can consume a feature before actual consumption. Returns availability and cost estimates based on the plan's consumption model. When Commet does not answer (a 5xx, a timeout or a network error after the retries), the SDK returns UsageCheckFallback with allowed and fallback set to true instead of failing, so an outage never blocks access.

### Parameters

- `CustomerID` (`string`, required)
- `FeatureCode` (`string`, required)
- `Quantity` (`int`, optional)

### Returns

`UsageCheck`

`UsageCheckFallback` when Commet does not answer.

## Track

`client.Usage.Track(ctx, ...)`

`POST /usage/events` · operation `track-usage`

Track a usage event for a metered feature. Deducts from balance/credits if applicable.

### Parameters

- `FeatureCode` (`string`, required)
- `CustomerID` (`string`, required)
- `EventID` (`string`, optional)
- `Timestamp` (`string`, optional)
- `Properties` (`[]TrackUsageParamsPropertiesItem`, optional)
- `Model` (`string`, optional) — Required when `inputTokens`, `outputTokens`, `cacheReadTokens` or `cacheWriteTokens` is sent. Cannot be combined with `value`.
- `InputTokens` (`int`, optional) — Required when `model`, `outputTokens`, `cacheReadTokens` or `cacheWriteTokens` is sent. Cannot be combined with `value`.
- `OutputTokens` (`int`, optional) — Required when `model`, `inputTokens`, `cacheReadTokens` or `cacheWriteTokens` is sent. Cannot be combined with `value`.
- `Value` (`float64`, optional) — Defaults to `1` unless `model` is sent. Cannot be combined with `model`, `inputTokens`, `outputTokens`, `cacheReadTokens` or `cacheWriteTokens`.
- `CacheReadTokens` (`int`, optional) — Requires `model`, `inputTokens` and `outputTokens`. Cannot be combined with `value`.
- `CacheWriteTokens` (`int`, optional) — Requires `model`, `inputTokens` and `outputTokens`. Cannot be combined with `value`.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`UsageEvent`

## Set

`client.Usage.Set(ctx, ...)`

`PUT /usage` · operation `set-usage`

Set a metered feature's usage to an exact value for the current period. Use the Idempotency-Key header to make retries safe.

### Parameters

- `CustomerID` (`string`, required)
- `FeatureCode` (`string`, required)
- `Value` (`int`, required)
- `Reason` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`UsageAdjustment`
