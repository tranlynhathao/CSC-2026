package rules

const benefitsCents int64 = 18750

func Deductions(grossCents int64) int64 {
	return grossCents*15/100 + benefitsCents
}
