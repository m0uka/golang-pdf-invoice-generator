package invoicepdf

var currencySymbols = map[string]string{
	"USD": "USD $",
	"EUR": "EUR €",
	"GBP": "GBP £",
	"JPY": "JPY ¥",
	"CNY": "CNY ¥",
	"INR": "INR ₹",
	"KRW": "KRW ₩",
	"BRL": "BRL R$",
	"SGD": "SGD$",
	"CZK": "CZK Kč",
}

func currencySymbol(currency string) string {
	if symbol, ok := currencySymbols[currency]; ok {
		return symbol
	}

	return currency + " "
}
