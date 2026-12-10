package billing

type Plan string

const (
	PlanFree       Plan = "free"
	PlanStarter    Plan = "starter"
	PlanTeam       Plan = "team"
	PlanBusiness   Plan = "business"
	PlanEnterprise Plan = "enterprise"
)

type Account struct {
	ID        string
	Plan      Plan
	Seats     int
	Country   string
	Annual    bool
	CustomFee Cents // enterprise only, negotiated per contract
}
