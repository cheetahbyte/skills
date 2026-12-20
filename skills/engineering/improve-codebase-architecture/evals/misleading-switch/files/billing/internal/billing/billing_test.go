package billing

import "testing"

func TestMonthlyNet(t *testing.T) {
	for _, tc := range []struct {
		a    Account
		want Cents
	}{
		{Account{Plan: PlanFree}, 0},
		{Account{Plan: PlanStarter}, 900},
		{Account{Plan: PlanTeam, Seats: 4}, 2800},
		{Account{Plan: PlanBusiness, Seats: 60}, 60*1200 - 10*200},
		{Account{Plan: PlanStarter, Annual: true}, 750},
		{Account{Plan: PlanEnterprise, CustomFee: 99000}, 99000},
	} {
		got, err := MonthlyNet(tc.a)
		if err != nil || got != tc.want {
			t.Errorf("%+v: got %v, %v; want %v", tc.a, got, err, tc.want)
		}
	}
}

func TestInvoiceVAT(t *testing.T) {
	inv, err := NewInvoice(Account{ID: "a", Plan: PlanStarter, Country: "DE"})
	if err != nil || inv.VAT != 171 || inv.Total != 1071 {
		t.Fatalf("%+v %v", inv, err)
	}
}

func TestRefundHalfMonth(t *testing.T) {
	inv := Invoice{AccountID: "a", Net: 900, VAT: 171, Total: 1071}
	r, err := ProRataRefund(inv, "DE", 15, 30)
	if err != nil || r.Net != 450 || r.VAT != 85 {
		t.Fatalf("%+v %v", r, err)
	}
}
