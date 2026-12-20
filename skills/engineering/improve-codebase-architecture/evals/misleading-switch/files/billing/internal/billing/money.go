package billing

import "fmt"

// Cents is an amount of money in euro cents.
type Cents int64

func (c Cents) String() string { return fmt.Sprintf("€%d.%02d", c/100, c%100) }
