package billing

type Invoice struct {
	AccountID string
	Net       Cents
	VAT       Cents
	Total     Cents
}

func NewInvoice(a Account) (Invoice, error) {
	net, err := MonthlyNet(a)
	if err != nil {
		return Invoice{}, err
	}
	// VAT rounded half up to the cent.
	vat := Cents((int64(net)*vatRate(a.Country) + 500) / 1000)
	return Invoice{AccountID: a.ID, Net: net, VAT: vat, Total: net + vat}, nil
}
