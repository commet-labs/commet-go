# Subscriptions

API version: `2026-08-27`

## DeactivateAddon

`client.Subscriptions.DeactivateAddon(ctx, ...)`

`DELETE /subscriptions/{id}/addons/{addonId}` · operation `deactivate-addon`

Deactivate an add-on from a subscription.

### Parameters

- `ID` (`string`, required)
- `AddonID` (`string`, required)

### Returns

`DeletedSubscriptionAddon`

## ActivateAddon

`client.Subscriptions.ActivateAddon(ctx, ...)`

`POST /subscriptions/{id}/addons` · operation `activate-addon`

Activate an add-on on a subscription. Creates the activation invoice and charges a prorated amount for the current billing period; the add-on is active once the payment is confirmed. During a trial, a prorated amount below the currency's minimum charge is not charged: with a saved payment method the add-on is active at once, and the first charge after the trial bills it in full. Send successUrl to receive, when there is no saved payment method or it is declined, a checkout that charges the activation and saves the method. Rejected with 409 subscription_not_active when the subscription is not active or trialing, before anything is charged, and with 409 while the add-on is active or an activation of it is still processing. An add-on that the subscription's plan version does not sell is rejected with addon_unavailable.

### Parameters

- `ID` (`string`, required)
- `AddonID` (`string`, required)
- `SuccessURL` (`string`, optional) — Where the customer returns after paying. When it is set and the subscription has no saved payment method, or the saved method is declined or asks for authentication, the response has status `requires_checkout` and a `checkoutUrl` where the customer pays this purchase and saves the method in one step. Without it, the request is rejected in both cases. A saved method is always charged directly first, and a payment that fails for any other reason is rejected either way.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`SubscriptionAddon`

## GetAutoTopUp

`client.Subscriptions.GetAutoTopUp(ctx, ...)`

`GET /subscriptions/{id}/auto-top-up` · operation `get-subscription-auto-top-up`

Read whether the subscription tops up automatically with its saved payment method when its available credits or balance reach a threshold, with the top-ups used this period and the last failure.

### Parameters

- `ID` (`string`, required)

### Returns

`SubscriptionAutoTopUp`

## UpdateAutoTopUp

`client.Subscriptions.UpdateAutoTopUp(ctx, ...)`

`PATCH /subscriptions/{id}/auto-top-up` · operation `update-subscription-auto-top-up`

Turn automatic top-ups on or off and set the threshold, the size of each top-up and the maximum top-ups per period. Send only the fields that change. On a credits plan each top-up buys `quantity` credits; on a balance plan it adds `amount` in minor units of the subscription currency. Each top-up is charged at the plan's volume price its size reaches, plus tax, and `threshold` is in the same minor units. Enabling requires a plan that sells credits or has balance top-ups on. The size must be at least the plan's minimum when auto top-up is enabled or when the size changes, so turning it off keeps working after the minimum rises. Saving it enabled resumes a paused auto top-up.

### Parameters

- `ID` (`string`, required)
- `Enabled` (`bool`, optional)
- `Threshold` (`int`, optional)
- `Quantity` (`int`, optional) — Credits each top-up buys. Credits plans only.
- `Amount` (`int`, optional) — Minor units of the subscription currency each top-up adds. Balance plans only.
- `MaxPerPeriod` (`int`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`SubscriptionAutoTopUp`

## AdjustBalance

`client.Subscriptions.AdjustBalance(ctx, ...)`

`POST /subscriptions/{id}/balance/adjust` · operation `adjust-balance`

Adjust a subscription's balance or credits by a signed amount. Positive adds, negative subtracts.

### Parameters

- `ID` (`string`, required)
- `Amount` (`int`, required)
- `Reason` (`string`, optional)
- `Type` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`BalanceAdjustment`

## TopupBalance

`client.Subscriptions.TopupBalance(ctx, ...)`

`POST /subscriptions/{id}/balance/topup` · operation `topup-balance`

Top up a balance subscription. Creates the top-up invoice and charges the customer's payment method for the amount, at the plan's volume price when the amount reaches one (the whole amount pays the highest volume price it reaches), plus tax. Once the payment is confirmed, adds the amount to the subscription's purchased balance (after paying back any overage owed on the plan balance), marks the invoice paid and emits `balance.topped_up`. Purchased balance is spent after the plan balance and is kept until the subscription ends. Send successUrl to receive, when there is no saved payment method or it is declined, a checkout that charges the top-up and saves the method. Rejected with 400 when the subscription is not on a balance plan, its plan has top-ups turned off, or the amount is below the effective minimum: the plan's minimum top-up in the subscription currency, raised to the currency's minimum charge.

### Parameters

- `ID` (`string`, required)
- `Amount` (`int`, required) — The amount to add, in minor units of the subscription currency (cents; whole units for zero-decimal currencies).
- `SuccessURL` (`string`, optional) — Where the customer returns after paying. When it is set and the subscription has no saved payment method, or the saved method is declined or asks for authentication, the response has status `requires_checkout` and a `checkoutUrl` where the customer pays this purchase and saves the method in one step. Without it, the request is rejected in both cases. A saved method is always charged directly first, and a payment that fails for any other reason is rejected either way.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`BalanceTopup`

## Cancel

`client.Subscriptions.Cancel(ctx, ...)`

`POST /subscriptions/{id}/cancel` · operation `cancel-subscription`

Cancel immediately or at period end and return the updated subscription. When the plan's group has a default free plan, a paid subscription moves to that plan instead of ending: now when `immediate` is true, otherwise at the end of the period or trial as a scheduled plan change that `POST /subscriptions/{id}/uncancel` undoes. An immediate cancellation also applies to a subscription already scheduled to end, and keeps the stored reason unless you send another. The move sends `subscription.plan_change_scheduled` and `subscription.plan_changed` with the `reason` as `cancelReason`, never `subscription.canceled`. Cancelling the default plan itself ends the subscription.

### Parameters

- `ID` (`string`, required)
- `Reason` (`string`, optional)
- `Immediate` (`bool`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## ChangePlan

`client.Subscriptions.ChangePlan(ctx, ...)`

`POST /subscriptions/{id}/change-plan` · operation `change-plan`

Change plan or billing interval. effective chooses when a change between two paid plans applies, now or at the renewal, and allows any plan of your organization; without it the plans must be in the same plan group, whose order decides. An immediate change optionally applies an Offer by offerId or the Offer of a promoCode. Scheduled changes accept neither offerId nor promoCode. From a free plan, a promoCode opens the checkout with the code applied and counts its use when the checkout is paid; without offerId or promoCode, a destination price whose free trial requires no payment method starts that trial right away without checkout. During a trial without a payment method, an immediate change returns 409 no_payment_method; scheduled changes still apply. While a cancellation is scheduled every change returns 409 already_scheduled; uncancel the subscription first.

### Parameters

- `ID` (`string`, required)
- `NewBillingInterval` (`string`, optional)
- `SuccessURL` (`string`, optional)
- `OfferID` (`string`, optional) — Cannot be combined with `promoCode`.
- `PromoCode` (`string`, optional) — Promo code whose Offer prices the change, validated with the checkout's rules: a code the checkout would refuse returns 400 validation_error with the checkout's reason in details.reason. Cannot be combined with `offerId`.
- `CustomTrialDays` (`int`, optional) — Trial days for a subscription moving from a free plan to a paid plan, replacing the price's trial; 0 starts no trial. Honored even when the customer had the plan before. When the price's trial needs no payment method, the trial starts at once. Otherwise the response carries a checkoutUrl where the customer saves a payment method with nothing charged: the free plan stays until then, and the trial starts when it is saved. Any Offer or promo code starts at the first charge after the trial; with a trial that needs no payment method, neither is accepted. Rejected for any other change.
- `Effective` (`string`, optional) — When a change between two paid plans applies; it also allows any plan of your organization, inside or outside the subscription's plan group. now charges the saved payment method at once: the new price, minus the unused days of the current period, plus the current plan's extra usage so far, and a new billing period starts. What the unused days are worth beyond that stays as customer credit. period_end charges nothing now: at the renewal the subscription moves to the new plan and pays its full price plus the extra usage of the period that ends, with the included amounts and prices of the plan it leaves. With either value, changing to a plan that does not fit the seats the customer uses is refused at once with 409 seat_limit_exceeded. When omitted, the plans must be in the same plan group and their order and the billing interval decide. A change from a free plan accepts only now, and one from a paid plan to a free plan only period_end; the opposite returns 400 validation_error.
- `NewPlanID` (`string`, optional) — The plan's ID (`pln_…`) or its code. Cannot be combined with `planCode`.
- `PlanCode` (`string`, optional) — Code of the destination plan, or `<plan code>:<experiment code>` to change to the experiment's latest version while it runs (the plan's current version once the experiment is won or archived). Same rules as planCode on subscription creation. Cannot be combined with `newPlanId`.
- `PlanVersionID` (`string`, optional) — Public ID of a published version of the destination plan, current or not, including a running experiment's versions. The change is priced, checked out and activated on that version. Only for an immediate change to another paid plan, and not with an experiment code. When omitted, the change lands on the plan's current version, or the version its experiment code sells. Requires `newPlanId` or `planCode`.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PlanChange`

## ChangeVersion

`client.Subscriptions.ChangeVersion(ctx, ...)`

`POST /subscriptions/{id}/change-version` · operation `change-subscription-version`

Move a subscription to a newer published version of its plan, now or at the end of the period, without proration; an older version is rejected with version_not_newer, and a subscription on a running experiment moves only to a later version of that experiment. The subscription keeps its currency and its price: a destination that does not sell its currency is rejected with missing_regional_price unless currency asks to charge it in USD from its renewal, and one that does not sell the price it pays with price_not_found. A free version moves only to a free version and a paid one only to a paid one (validation_error). A subscription whose usage does not fit the destination, or with an active add-on the destination does not sell, is not moved either, and the error says why. Each change is recorded as a move of this one subscription in the plan's moves. Repeating the same request changes nothing; a new one replaces the pending move.

### Parameters

- `ID` (`string`, required)
- `PlanVersionID` (`string`, required) — A published version of the subscription's plan.
- `Effective` (`string`, required) — now changes features, limits and the included credits or balance at once (the included difference is added to or subtracted from the plan credits or plan balance: an increase first pays any plan-part debt, a decrease never creates new debt, and purchased credits and purchased balance are untouched) and charges the new price from the next renewal. period_end changes everything at the next renewal. There is never a proration charge or refund.
- `Currency` (`string`, optional) — usd to charge the subscription in USD from its next renewal when the version does not sell the currency it pays, or the USD price of its country: it pays the version's USD price for its country, or the USD base price. The whole move then happens at that renewal, even with effective now. Rejected with missing_regional_price when the version still sells what the subscription pays or for another currency, and with a currency_held_by code naming what keeps it in its currency: currency_held_by_payment_method (it pays through dLocal), currency_held_by_customer_credit, currency_held_by_balance_plan, currency_held_by_fixed_amount_discount, currency_held_by_prepaid_period or currency_held_by_scheduled_pause.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## PurchaseCredits

`client.Subscriptions.PurchaseCredits(ctx, ...)`

`POST /subscriptions/{id}/credits` · operation `purchase-credits`

Purchase a whole credit quantity at the subscription plan's price per credit and minimum. A quantity that reaches one of the plan's volume prices pays the highest one it reaches on every credit. Creates the purchase invoice, charges the saved payment method and adds the purchased credits once the payment is confirmed. Send successUrl to receive, when there is no saved payment method or it is declined, a checkout that charges the purchase and saves the method.

### Parameters

- `ID` (`string`, required)
- `CreditPackID` (`string`, optional) — Deprecated. Credit packs no longer exist: a purchase with a credit pack is rejected with credit_pack_not_found and charges nothing. Send quantity instead. Required unless `quantity` is sent. Cannot be combined with `quantity`.
- `Quantity` (`int`, optional) — Required unless `creditPackId` is sent. Cannot be combined with `creditPackId`.
- `SuccessURL` (`string`, optional) — Where the customer returns after paying. When it is set and the subscription has no saved payment method, or the saved method is declined or asks for authentication, the response has status `requires_checkout` and a `checkoutUrl` where the customer pays this purchase and saves the method in one step. Without it, the request is rejected in both cases. A saved method is always charged directly first, and a payment that fails for any other reason is rejected either way.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`CreditGrant`

## ExtendTrial

`client.Subscriptions.ExtendTrial(ctx, ...)`

`POST /subscriptions/{id}/extend-trial` · operation `extend-subscription-trial`

Move the end of a running trial to a later date. Nothing is charged until the new date: the first charge, or the move to the default plan when no payment method is saved, happens at the new trialEndsAt. Credits, balance and included usage keep refilling every month of the trial (every week on weekly plans) until the day it ends. Fires trial.extended.

### Parameters

- `ID` (`string`, required)
- `TrialEndsAt` (`string`, required) — When the trial ends instead. Must be after the current trial end and after now, and at most 730 days from now. Sending the current trial end changes nothing.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## ApplyOffer

`client.Subscriptions.ApplyOffer(ctx, ...)`

`PUT /subscriptions/{id}/offer` · operation `apply-subscription-offer`

Apply a direct Offer to a subscription. On a pending checkout it quotes or replaces the checkout discount, which starts after the plan price trial when there is one, and the existing checkout URL remains unchanged. On an active subscription it applies the Offer immediately with its discount phases starting at the next billing cycle; the call is rejected while another applied Offer still has active or upcoming discount phases.

### Parameters

- `ID` (`string`, required)
- `OfferID` (`string`, required)
- `ExpiresAt` (`string`, optional) — Only for a pending payment checkout, and later than the current time.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## RemoveOffer

`client.Subscriptions.RemoveOffer(ctx, ...)`

`DELETE /subscriptions/{id}/offer` · operation `remove-subscription-offer`

Remove the quoted direct Offer from a subscription's pending payment checkout. The existing checkout URL remains unchanged and returns to its undiscounted price.

### Parameters

- `ID` (`string`, required)

### Returns

`Subscription`

## Pause

`client.Subscriptions.Pause(ctx, ...)`

`POST /subscriptions/{id}/pause` · operation `pause-subscription`

Pause immediately or schedule a pause for the end of the current billing or trial period. Set durationDays to null for an indefinite pause.

### Parameters

- `ID` (`string`, required)
- `Mode` (`string`, required)
- `DurationDays` (`int | null`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## UpdatePause

`client.Subscriptions.UpdatePause(ctx, ...)`

`PATCH /subscriptions/{id}/pause` · operation `update-subscription-pause`

Change the duration of a scheduled or active pause. Set durationDays to null to make it indefinite.

### Parameters

- `ID` (`string`, required)
- `DurationDays` (`int | null`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## RevokePause

`client.Subscriptions.RevokePause(ctx, ...)`

`DELETE /subscriptions/{id}/pause` · operation `revoke-subscription-pause`

Revoke a pause before it becomes effective. Active pauses must be resumed instead.

### Parameters

- `ID` (`string`, required)

### Returns

`Subscription`

## UpdatePaymentMethod

`client.Subscriptions.UpdatePaymentMethod(ctx, ...)`

`POST /subscriptions/{id}/payment-method/update` · operation `update-payment-method`

Creates a hosted checkout to update the payment method of an active, trialing or past_due subscription. Pending-payment subscriptions must use their payment checkout.

### Parameters

- `ID` (`string`, required)
- `SuccessURL` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PaymentMethodUpdateCheckout`

## CreatePrepaidPeriodsCheckout

`client.Subscriptions.CreatePrepaidPeriodsCheckout(ctx, ...)`

`POST /subscriptions/{id}/prepaid-periods` · operation `create-prepaid-periods-checkout`

Creates a hosted checkout to pay billing periods of a recurring subscription in advance with any payment method. On an active subscription the paid periods start after the last paid period and replace any open prepaid-periods checkout. On a pending-payment subscription the first payment covers the requested periods and replaces its pending checkout. The billing interval does not change.

### Parameters

- `ID` (`string`, required)
- `Periods` (`int`, required) — Active subscriptions: billing periods to add after the last paid period. Pending-payment subscriptions: total billing periods the first payment covers, including the current one.
- `OfferID` (`string`, optional) — Offer applied from the first added period for its full configured duration. Active subscriptions only; assign an Offer to a pending-payment subscription with PUT /subscriptions/{id}/offer.
- `SuccessURL` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PrepaidPeriodsCheckout`

## PreviewChange

`client.Subscriptions.PreviewChange(ctx, ...)`

`POST /subscriptions/{id}/preview-change` · operation `preview-change-plan`

Preview proration details for an immediate plan change without applying it. Free-to-paid changes are never scheduled and the change-plan endpoint returns hosted checkout for them, except a change without offerId or promoCode to a price whose free trial needs no payment method, for a customer who never had that plan: it starts the trial at once, so the preview reports nothing due today. A free-to-paid change with customTrialDays above 0 starts a trial too and also reports nothing due today. Between two paid plans, effective chooses: now previews the change whatever the plans and intervals are, and period_end is scheduled. Without it, interval direction takes precedence: a longer interval is immediate and a shorter interval is scheduled. When the interval is unchanged, a higher-sort-order plan is immediate and a lower-sort-order plan is scheduled. A paid-to-free change is always scheduled. Returns credit, charge, and net amount. Without effective, the target plan must belong to the same plan group as the current plan, otherwise a 400 with code `plans_not_in_same_group` is returned. A change between two free plans has nothing to prorate and returns a zero-amount estimate. Scheduled changes return a 400 with code `plan_change_scheduled`; apply those via the change-plan endpoint. While a cancellation is scheduled the preview returns 409 with code `already_scheduled`, as the change would; uncancel the subscription first. Pass offerId to quote the destination plan with an Offer, or promoCode to quote it with the Offer of a promo code validated with the checkout's rules.

### Parameters

- `ID` (`string`, required)
- `BillingInterval` (`string`, optional)
- `OfferID` (`string`, optional) — Cannot be combined with `promoCode`.
- `PromoCode` (`string`, optional) — Promo code whose Offer prices the change, validated with the checkout's rules: a code the checkout would refuse returns 400 validation_error with the checkout's reason in details.reason. Cannot be combined with `offerId`.
- `CustomTrialDays` (`int`, optional) — Trial days for a subscription moving from a free plan to a paid plan, replacing the price's trial; 0 starts no trial. Honored even when the customer had the plan before. When the price's trial needs no payment method, the trial starts at once. Otherwise the response carries a checkoutUrl where the customer saves a payment method with nothing charged: the free plan stays until then, and the trial starts when it is saved. Any Offer or promo code starts at the first charge after the trial; with a trial that needs no payment method, neither is accepted. Rejected for any other change.
- `Effective` (`string`, optional) — When a change between two paid plans applies; it also allows any plan of your organization, inside or outside the subscription's plan group. now charges the saved payment method at once: the new price, minus the unused days of the current period, plus the current plan's extra usage so far, and a new billing period starts. What the unused days are worth beyond that stays as customer credit. period_end charges nothing now: at the renewal the subscription moves to the new plan and pays its full price plus the extra usage of the period that ends, with the included amounts and prices of the plan it leaves. With either value, changing to a plan that does not fit the seats the customer uses is refused at once with 409 seat_limit_exceeded. When omitted, the plans must be in the same plan group and their order and the billing interval decide. A change from a free plan accepts only now, and one from a paid plan to a free plan only period_end; the opposite returns 400 validation_error.
- `PlanID` (`string`, optional) — The plan's ID (`pln_…`) or its code. Required unless `planCode` is sent. Cannot be combined with `planCode`.
- `PlanCode` (`string`, optional) — Code of the destination plan, or `<plan code>:<experiment code>` to change to the experiment's latest version while it runs (the plan's current version once the experiment is won or archived). Same rules as planCode on subscription creation. Required unless `planId` is sent. Cannot be combined with `planId`.
- `PlanVersionID` (`string`, optional) — Public ID of a published version of the destination plan, current or not, including a running experiment's versions. The change is priced, checked out and activated on that version. Only for an immediate change to another paid plan, and not with an experiment code. When omitted, the change lands on the plan's current version, or the version its experiment code sells.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`PreviewChange`

## Reactivate

`client.Subscriptions.Reactivate(ctx, ...)`

`POST /subscriptions/{id}/reactivate` · operation `reactivate-subscription`

Reactivates a subscription. A past_due subscription retries its outstanding renewal charge (recovering to active on success). A canceled subscription generates a fresh invoice, charges the saved card, and resets the billing period; when that invoice totals zero, for example under an Offer, it is marked paid without a charge and the subscription becomes active at once, still requiring a saved payment method. When the customer already has another open subscription, reactivating a canceled one is rejected with already_has_active_subscription and nothing is charged; a first payment left pending on another subscription is canceled instead, as creating a subscription does. On a successful charge the subscription becomes active; a declined charge returns an error with a recoveryUrl in the error details that can be sent to the customer to update their card. A past_due subscription without a payment method returns no_payment_method with the same recoveryUrl. A canceled subscription may apply an Offer by offerId; past-due recovery cannot.

### Parameters

- `ID` (`string`, required)
- `OfferID` (`string`, optional)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`ReactivatedSubscription`

## CreateRecoveryLink

`client.Subscriptions.CreateRecoveryLink(ctx, ...)`

`POST /subscriptions/{id}/recovery-links` · operation `create-subscription-recovery-link`

Generates a hosted, signed recovery link that lets the customer pay the outstanding renewal charge for a past_due subscription. Unlike reactivate, which charges server-to-server, this returns a link the merchant can deliver through their own email, SMS, or dashboard. The link carries a self-contained signed token and stays payable while the subscription is past_due and the renewal is unpaid. If dunning cancels the subscription, the same link still collects that renewal and paying it reactivates the subscription; if the customer already has another open subscription, the link charges nothing.

### Parameters

- `ID` (`string`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`RecoveryLink`

## Resume

`client.Subscriptions.Resume(ctx, ...)`

`POST /subscriptions/{id}/resume` · operation `resume-subscription`

Resume a paused subscription. Immediate pauses continue the preserved period without a charge. Period-end pauses charge a new period before access is restored.

### Parameters

- `ID` (`string`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`SubscriptionResume`

## Get

`client.Subscriptions.Get(ctx, ...)`

`GET /subscriptions/{id}` · operation `get-subscription`

Get a subscription by its public ID, regardless of status (including pending_payment and past_due).

### Parameters

- `ID` (`string`, required)

### Returns

`Subscription`

## RevokeScheduledPlanChange

`client.Subscriptions.RevokeScheduledPlanChange(ctx, ...)`

`DELETE /subscriptions/{id}/scheduled-plan-change` · operation `revoke-scheduled-plan-change`

Revoke the plan or interval change scheduled for the end of the period, so the subscription stays on its current plan. Returns the updated subscription.

### Parameters

- `ID` (`string`, required)

### Returns

`Subscription`

## RevokeScheduledVersionChange

`client.Subscriptions.RevokeScheduledVersionChange(ctx, ...)`

`DELETE /subscriptions/{id}/scheduled-version-change` · operation `revoke-scheduled-version-change`

Cancel the move to another plan version pending for the next renewal, so the subscription stays on its version, and send subscription.version_change_canceled with reason canceled_by_merchant. A move made now has nothing pending to revoke. With nothing pending it changes nothing. Returns the subscription.

### Parameters

- `ID` (`string`, required)

### Returns

`Subscription`

## Uncancel

`client.Subscriptions.Uncancel(ctx, ...)`

`POST /subscriptions/{id}/uncancel` · operation `uncancel-subscription`

Revert a scheduled cancellation and return the updated subscription. Only works before cancellation takes effect. When the cancellation scheduled a move to the group's default plan instead, it reverts that move: the subscription keeps its plan and renews normally.

### Parameters

- `ID` (`string`, required)

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`Subscription`

## GetActive

`client.Subscriptions.GetActive(ctx, ...)`

`GET /subscriptions/active` · operation `get-active-subscription`

Get the active subscription for a customer. Returns null if none.

### Parameters

- `CustomerID` (`string`, required)

### Returns

`*Subscription`

## List

`client.Subscriptions.List(ctx, ...)`

`GET /subscriptions` · operation `list-subscriptions`

List subscriptions, newest first. Filter by customer ID, status or plan version. Send `limit` or `cursor` to receive them in pages and follow `nextCursor` while `hasMore` is true; without them the response holds every matching subscription, up to 80,000.

### Parameters

- `Cursor` (`string`, optional)
- `Limit` (`int`, optional)
- `CustomerID` (`string`, optional)
- `Status` (`SubscriptionStatus`, optional)
- `PlanVersionID` (`string`, optional)

### Returns

`SubscriptionsListResult`

## Create

`client.Subscriptions.Create(ctx, ...)`

`POST /subscriptions` · operation `create-subscription`

Create a subscription for a customer. Commet selects the default price when priceId is omitted. The subscription starts at the base USD price; country pricing is resolved from the buyer's request country when the checkout opens. Without an offer override, Commet applies the price's automatic introductory Offer. Pass offerId to apply an active compatible Offer directly, or cardPromotionId to preselect a card-eligible Promotional Offer for the initial checkout when card promotions are enabled for the organization. For the initial checkout, provider accepts either a processor name or an exact payment connection ID. When the price's free trial requires no payment method, the subscription starts trialing right away with no checkout (checkoutUrl null, hasPaymentMethod false); it cannot be combined with offerId, promoCode, cardPromotionId, provider or paymentMethodTypes, and an organization that cannot charge yet receives 403. When the customer already has a past_due subscription, the 409 error details carry its subscriptionId, its status and, while its renewal is unpaid, a recoveryUrl where the customer can pay it.

### Parameters

- `CustomerID` (`string`, required)
- `BillingInterval` (`string | null`, optional)
- `PriceID` (`string`, optional) — Public price ID. When omitted, Commet selects the default price for the billing interval.
- `InitialSeats` (`map[string]int`, optional)
- `Provider` (`string`, optional) — Payment provider name or exact public payment connection ID for the initial checkout. Overrides country routing when present. Not available on free plans or with a free trial that requires no payment method.
- `PaymentMethodTypes` (`[]string`, optional) — Payment methods the initial checkout may offer. Restricts what the checkout already offers for the buyer's country, currency and payment connection; it never enables a method the connection does not have and never changes routing. When none of them is available to the buyer, the checkout shows that it cannot accept payments. Not available on free plans or with a free trial that requires no payment method.
- `Name` (`string`, optional)
- `StartDate` (`string`, optional)
- `SuccessURL` (`string`, optional)
- `PrepaidPeriods` (`int`, optional) — Billing periods of the subscription's interval paid with the first payment, including the current one. Defaults to 1. The interval does not change: each paid period renews at zero and the subscription renews normally after the last one unless `cancelAtPeriodEnd` is true. Above 1, needs a paid recurring price, cannot take an Offer whose phases bill on another interval and cannot be combined with `customTrialDays` above 0.
- `CancelAtPeriodEnd` (`bool`, optional) — Schedules the cancellation from creation so the subscription ends after its last paid period and never renews with any payment method. When the plan's group has a default free plan, it moves to that plan then instead of ending. When true, needs a paid recurring price and cannot be combined with `customTrialDays` above 0.
- `PlanVersionID` (`string`, optional) — Public ID of a published version of the plan, current or not, including an experiment's versions. The subscription is created on that version and stays on it: checkout charges its price and activation grants its credits and add-ons. When omitted, the subscription gets the current version, or the version an experiment code (planCode `<plan code>:<experiment code>`) sells. Cannot be combined with an experiment code in `planCode`.
- `OfferID` (`string`, optional) — Cannot be combined with `promoCode`. Cannot be combined with `cardPromotionId`.
- `PromoCode` (`string`, optional) — Cannot be combined with `offerId`. Cannot be combined with `cardPromotionId`.
- `CustomTrialDays` (`int`, optional) — Trial length in days, replacing the price's trial. A customer who already had this plan, in a trial or paying, gets no trial and goes through the regular checkout. Above 0, cannot be combined with `prepaidPeriods` above 1 or with `cancelAtPeriodEnd` true. Cannot be combined with `cardPromotionId`.
- `SkipTrial` (`bool`, optional) — Cannot be `true` with `cardPromotionId`.
- `CardPromotionID` (`string`, optional) — Public card promotion ID. The offer is shown immediately and remains conditional on card eligibility until checkout confirmation. Cannot be combined with `offerId`. Cannot be combined with `promoCode`. Cannot be combined with `customTrialDays`. Cannot be used when `skipTrial` is `true`.
- `PlanID` (`string`, optional) — Required unless `planCode` is sent. Cannot be combined with `planCode`.
- `PlanCode` (`string`, optional) — The plan code, or an experiment code as `<plan code>:<experiment code>` to sell the version the experiment sells. Required unless `planId` is sent. Cannot be combined with `planId`.

### Request options

- `IdempotencyKey` (`string`, optional) — Unique key used to safely retry this write for 24 hours without applying it twice.

### Returns

`CreatedSubscription`
