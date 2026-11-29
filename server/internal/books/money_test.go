package books

import "testing"

func TestComputeTotals(t *testing.T) {
	lines := []LineCalc{
		{QuantityX100: 250, UnitPrice: 120_000_00, Taxable: true},
		{QuantityX100: 100, UnitPrice: 45_000_00, Taxable: false},
		{QuantityX100: 33, UnitPrice: 1_001, Taxable: true},
	}
	got := ComputeTotals(lines, 750)
	if got.Amounts[0] != 300_000_00 || got.Amounts[1] != 45_000_00 || got.Amounts[2] != 330 {
		t.Fatalf("line amounts = %v", got.Amounts)
	}
	if got.Subtotal != 345_000_00+330 {
		t.Fatalf("subtotal = %d", got.Subtotal)
	}
	wantTax := roundDiv((300_000_00+330)*750, 10000)
	if got.Tax != wantTax || got.Total != got.Subtotal+got.Tax {
		t.Fatalf("tax = %d total = %d", got.Tax, got.Total)
	}
}

func TestRoundDivHalfUp(t *testing.T) {
	cases := []struct{ n, d, want int64 }{{5, 10, 1}, {4, 10, 0}, {15, 10, 2}, {-15, 10, -2}, {0, 10, 0}}
	for _, c := range cases {
		if got := roundDiv(c.n, c.d); got != c.want {
			t.Errorf("roundDiv(%d,%d) = %d, want %d", c.n, c.d, got, c.want)
		}
	}
}

func TestQuantityX100(t *testing.T) {
	if QuantityX100(0.1) != 10 {
		t.Fatal("0.1 should be 10")
	}
	if QuantityX100(2.5) != 250 {
		t.Fatal("2.5 should be 250")
	}
}

func TestCheckBalanced(t *testing.T) {
	if err := checkBalanced([]Line{{Debit: 100}, {Credit: 60}, {Credit: 40}}); err != nil {
		t.Fatal(err)
	}
	if err := checkBalanced([]Line{{Debit: 100}, {Credit: 60}}); err == nil {
		t.Fatal("unbalanced entry accepted")
	}
	if err := checkBalanced([]Line{{Debit: 100, Credit: 100}}); err == nil {
		t.Fatal("line with both sides accepted")
	}
	if err := checkBalanced(nil); err == nil {
		t.Fatal("empty entry accepted")
	}
}
