package billing

import "fmt"

// MonthlyNet returns the pre-tax monthly price for an account.
// This is the only place that knows how each plan is priced.
func MonthlyNet(a Account) (Cents, error) {
	var price Cents
	switch a.Plan {
	case PlanFree:
		return 0, nil
	case PlanStarter:
		price = 900
	case PlanTeam:
		if a.Seats < 3 {
			return 0, fmt.Errorf("team plan needs at least 3 seats, got %d", a.Seats)
		}
		price = Cents(a.Seats) * 700
	case PlanBusiness:
		price = Cents(a.Seats) * 1200
		if a.Seats > 50 {
			price -= Cents(a.Seats-50) * 200
		}
	case PlanEnterprise:
		if a.CustomFee <= 0 {
			return 0, fmt.Errorf("enterprise account %s has no negotiated fee", a.ID)
		}
		return a.CustomFee, nil
	default:
		return 0, fmt.Errorf("unknown plan %q", a.Plan)
	}
	if a.Annual {
		price = price * 10 / 12
	}
	return price, nil
}
