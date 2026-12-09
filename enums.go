package commet

type BillingInterval string

const (
	BillingIntervalWeekly     BillingInterval = "weekly"
	BillingIntervalMonthly    BillingInterval = "monthly"
	BillingIntervalQuarterly  BillingInterval = "quarterly"
	BillingIntervalSemiannual BillingInterval = "semiannual"
	BillingIntervalYearly     BillingInterval = "yearly"
	BillingIntervalOneTime    BillingInterval = "one_time"
)

type ConsumptionModel string

const (
	ConsumptionModelMetered ConsumptionModel = "metered"
	ConsumptionModelCredits ConsumptionModel = "credits"
	ConsumptionModelBalance ConsumptionModel = "balance"
)

type FeatureType string

const (
	FeatureTypeBoolean FeatureType = "boolean"
	FeatureTypeUsage   FeatureType = "usage"
	FeatureTypeSeats   FeatureType = "seats"
	FeatureTypeQuota   FeatureType = "quota"
)

type InvoiceType string

const (
	InvoiceTypeRecurring       InvoiceType = "recurring"
	InvoiceTypeOverage         InvoiceType = "overage"
	InvoiceTypePlanChange      InvoiceType = "plan_change"
	InvoiceTypeAdjustment      InvoiceType = "adjustment"
	InvoiceTypeCreditPurchase  InvoiceType = "credit_purchase"
	InvoiceTypeBalanceTopup    InvoiceType = "balance_topup"
	InvoiceTypeAddonActivation InvoiceType = "addon_activation"
	InvoiceTypeOneTimePayment  InvoiceType = "one_time_payment"
	InvoiceTypeReactivation    InvoiceType = "reactivation"
	InvoiceTypeResume          InvoiceType = "resume"
	InvoiceTypePrepayment      InvoiceType = "prepayment"
)

type PaymentMethod string

const (
	PaymentMethodCard        PaymentMethod = "card"
	PaymentMethodOxxo        PaymentMethod = "oxxo"
	PaymentMethodMercadoPago PaymentMethod = "mercado_pago"
	PaymentMethodGooglePay   PaymentMethod = "google_pay"
	PaymentMethodSmartpix    PaymentMethod = "smartpix"
	PaymentMethodApplePay    PaymentMethod = "apple_pay"
	PaymentMethodLink        PaymentMethod = "link"
	PaymentMethodNequi       PaymentMethod = "nequi"
)

type PaymentProvider string

const (
	PaymentProviderStripe PaymentProvider = "stripe"
	PaymentProviderCommet PaymentProvider = "commet"
	PaymentProviderDlocal PaymentProvider = "dlocal"
)

type SubPaymentMethod string

const (
	SubPaymentMethodCreditCard   SubPaymentMethod = "credit_card"
	SubPaymentMethodDebitCard    SubPaymentMethod = "debit_card"
	SubPaymentMethodPrepaidCard  SubPaymentMethod = "prepaid_card"
	SubPaymentMethodBankTransfer SubPaymentMethod = "bank_transfer"
	SubPaymentMethodAccountMoney SubPaymentMethod = "account_money"
)

type SubscriptionStatus string

const (
	SubscriptionStatusDraft          SubscriptionStatus = "draft"
	SubscriptionStatusPendingPayment SubscriptionStatus = "pending_payment"
	SubscriptionStatusTrialing       SubscriptionStatus = "trialing"
	SubscriptionStatusActive         SubscriptionStatus = "active"
	SubscriptionStatusPastDue        SubscriptionStatus = "past_due"
	SubscriptionStatusPaused         SubscriptionStatus = "paused"
	SubscriptionStatusCanceled       SubscriptionStatus = "canceled"
)

type Timezone string

const (
	TimezoneUTC                Timezone = "UTC"
	TimezoneAmericaNewYork     Timezone = "America/New_York"
	TimezoneAmericaChicago     Timezone = "America/Chicago"
	TimezoneAmericaDenver      Timezone = "America/Denver"
	TimezoneAmericaLosAngeles  Timezone = "America/Los_Angeles"
	TimezoneAmericaSaoPaulo    Timezone = "America/Sao_Paulo"
	TimezoneAmericaMexicoCity  Timezone = "America/Mexico_City"
	TimezoneAmericaBuenosAires Timezone = "America/Buenos_Aires"
	TimezoneAmericaSantiago    Timezone = "America/Santiago"
	TimezoneAmericaBogota      Timezone = "America/Bogota"
	TimezoneAmericaLima        Timezone = "America/Lima"
	TimezoneAmericaAsuncion    Timezone = "America/Asuncion"
	TimezoneEuropeLondon       Timezone = "Europe/London"
	TimezoneEuropeParis        Timezone = "Europe/Paris"
	TimezoneEuropeBerlin       Timezone = "Europe/Berlin"
	TimezoneEuropeMadrid       Timezone = "Europe/Madrid"
	TimezoneAsiaTokyo          Timezone = "Asia/Tokyo"
	TimezoneAsiaShanghai       Timezone = "Asia/Shanghai"
	TimezoneAsiaSingapore      Timezone = "Asia/Singapore"
	TimezoneAsiaDubai          Timezone = "Asia/Dubai"
	TimezoneAustraliaSydney    Timezone = "Australia/Sydney"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusSucceeded TransactionStatus = "succeeded"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusRefunded  TransactionStatus = "refunded"
	TransactionStatusDisputed  TransactionStatus = "disputed"
)
