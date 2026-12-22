package termix

import "testing"

func TestMoneyRoundTrip(t *testing.T) {
	for _, v := range []string{"0", "1", "1.5", "24.28", "1000000", "0.000001"} {
		b, err := ToBaseUnits(v, 18)
		if err != nil {
			t.Fatalf("ToBaseUnits(%q): %v", v, err)
		}
		got := FromBaseUnits(b, 18)
		if got != v {
			t.Errorf("round-trip %q -> %q", v, got)
		}
	}
}

func TestMoneyExact(t *testing.T) {
	b, _ := ToBaseUnits("24.28", 18)
	if b.String() != "24280000000000000000" {
		t.Errorf("24.28@18 = %s", b.String())
	}
	b2, _ := ToBaseUnits("0.1", 6)
	if b2.String() != "100000" {
		t.Errorf("0.1@6 = %s", b2.String())
	}
}

func TestMoneyOverPrecision(t *testing.T) {
	if _, err := ToBaseUnits("1.1234567", 6); err == nil {
		t.Error("expected error for over-precise amount")
	}
}

func TestMoneyNegative(t *testing.T) {
	b, _ := ToBaseUnits("-1.5", 18)
	if FromBaseUnits(b, 18) != "-1.5" {
		t.Error("negative round-trip failed")
	}
}

func TestToBaseUnitsRequiresDigits(t *testing.T) {
	for _, amount := range []string{"", "-", ".", "-."} {
		if _, err := ToBaseUnits(amount, 6); err == nil {
			t.Errorf("ToBaseUnits(%q, 6) accepted an amount without digits", amount)
		}
	}
}

func TestToBaseUnitsImplicitZero(t *testing.T) {
	for amount, want := range map[string]string{"0": "0", ".5": "500000", "-.5": "-500000"} {
		got, err := ToBaseUnits(amount, 6)
		if err != nil || got.String() != want {
			t.Errorf("ToBaseUnits(%q, 6) = %v, %v; want %s, nil", amount, got, err, want)
		}
	}
}
