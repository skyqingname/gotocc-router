package payment

// CurrencyPrecisionOverrides exposes a copy for set-based reconciliation of
// historical payment fees. Unlisted currencies use the normal two decimals.
func CurrencyPrecisionOverrides() map[string]int {
	out := make(map[string]int, len(paymentCurrencyAmountUnits))
	for code, unit := range paymentCurrencyAmountUnits {
		out[code] = unit.maxFractionDigits
	}
	return out
}
