package books

import "math"

type LineCalc struct {
	QuantityX100 int64
	UnitPrice    int64
	Taxable      bool
}

func roundDiv(n, d int64) int64 {
	if d == 0 {
		return 0
	}
	if n >= 0 {
		return (n + d/2) / d
	}
	return -((-n + d/2) / d)
}

func LineAmount(l LineCalc) int64 {
	return roundDiv(l.QuantityX100*l.UnitPrice, 100)
}

type Totals struct {
	Subtotal int64
	Tax      int64
	Total    int64
	Amounts  []int64
}

func ComputeTotals(lines []LineCalc, vatBP int) Totals {
	var t Totals
	var taxable int64
	for _, l := range lines {
		a := LineAmount(l)
		t.Amounts = append(t.Amounts, a)
		t.Subtotal += a
		if l.Taxable {
			taxable += a
		}
	}
	t.Tax = roundDiv(taxable*int64(vatBP), 10000)
	t.Total = t.Subtotal + t.Tax
	return t
}

func QuantityX100(q float64) int64 {
	return int64(math.Round(q * 100))
}
