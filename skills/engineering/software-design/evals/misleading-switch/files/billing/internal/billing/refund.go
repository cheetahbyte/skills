package billing

import "fmt"

type Refund struct {
	AccountID string
	Net       Cents
	VAT       Cents
	Total     Cents
}

// ProRataRefund refunds the unused part of the current month.
func ProRataRefund(inv Invoice, country string, unusedDays, daysInMonth int) (Refund, error) {
	if unusedDays < 0 || unusedDays > daysInMonth {
		return Refund{}, fmt.Errorf("unused days %d out of range", unusedDays)
	}
	net := inv.Net * Cents(unusedDays) / Cents(daysInMonth)
	vat := Cents(int64(net) * vatRate(country) / 1000)
	return Refund{AccountID: inv.AccountID, Net: net, VAT: vat, Total: net + vat}, nil
}
