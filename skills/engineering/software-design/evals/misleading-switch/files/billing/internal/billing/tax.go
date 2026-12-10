package billing

// vatPermille is VAT in tenths of a percent, by country.
var vatPermille = map[string]int64{"DE": 190, "AT": 200, "FR": 200, "NL": 210}

func vatRate(country string) int64 { return vatPermille[country] }
