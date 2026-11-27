package seatcost

import "testing"

func cheapest(t *testing.T, n int, b Billing, vendor string) Option {
	t.Helper()
	opts, err := Options(n, b)
	if err != nil {
		t.Fatal(err)
	}
	o, ok := Cheapest(opts, vendor)
	if !ok {
		t.Fatalf("no %s option for %d", vendor, n)
	}
	return o
}

func TestDripifyPerUserRates(t *testing.T) {
	if got := cheapest(t, 1, Monthly, "Dripify").PerMonth; got != 79 {
		t.Errorf("Pro monthly: %v", got)
	}
	if got := cheapest(t, 1, Annual, "Dripify").PerMonth; got != 59 {
		t.Errorf("Pro annual: %v", got)
	}
	if got := cheapest(t, 5, Annual, "Dripify").PerMonth; got != 295 {
		t.Errorf("five Pro seats annual: %v", got)
	}
}

func TestHeyReachGrowthRates(t *testing.T) {
	cases := []struct {
		n int
		b Billing
		w float64
	}{{1, Monthly, 79}, {3, Quarterly, 216}, {9, Annual, 576}, {10, Monthly, 590}, {12, Quarterly, 648}, {15, Annual, 720}}
	for _, c := range cases {
		if got := cheapest(t, c.n, c.b, "HeyReach").PerMonth; got != c.w {
			t.Errorf("%d senders %s: got %v want %v", c.n, c.b, got, c.w)
		}
	}
}

func TestAgencyBundlesTakeOverWhenCheaper(t *testing.T) {
	// 25 senders: Growth 10-50 would be 25*59 = 1475 monthly; the Agency bundle is 999
	o := cheapest(t, 25, Monthly, "HeyReach")
	if o.Plan != "Agency (25 senders)" || o.PerMonth != 999 {
		t.Errorf("got %+v", o)
	}
	o = cheapest(t, 50, Annual, "HeyReach")
	if o.Plan != "Agency (50 senders)" || o.PerMonth != 1120 {
		t.Errorf("got %+v", o)
	}
}

func TestSmallTeamsStayOnGrowth(t *testing.T) {
	o := cheapest(t, 12, Annual, "HeyReach")
	if o.Plan != "Growth (10 to 50 senders)" || o.PerMonth != 576 {
		t.Errorf("got %+v", o)
	}
}

func TestUnlimitedAndLimits(t *testing.T) {
	o := cheapest(t, 120, Monthly, "HeyReach")
	if o.Plan != "Unlimited" || o.PerMonth != 2999 {
		t.Errorf("got %+v", o)
	}
	opts, err := Options(301, Monthly)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := Cheapest(opts, "HeyReach"); ok {
		t.Error("301 senders is above the Unlimited fair-use cap of 300")
	}
	if _, err := Options(0, Monthly); err == nil {
		t.Error("zero senders must be rejected")
	}
}

func TestContactSalesFlagFromTenSeats(t *testing.T) {
	if cheapest(t, 9, Monthly, "Dripify").ContactNote != "" {
		t.Error("9 seats should carry no note")
	}
	if cheapest(t, 10, Monthly, "Dripify").ContactNote == "" {
		t.Error("10 seats should carry the contact sales note")
	}
}

func TestQuarterlyNotStatedForDripify(t *testing.T) {
	opts, _ := Options(2, Quarterly)
	if _, ok := Cheapest(opts, "Dripify"); ok {
		t.Error("the page states no quarterly price for Dripify")
	}
}

func TestYearCost(t *testing.T) {
	if got := YearCost(Option{PerMonth: 100}); got != 1200 {
		t.Errorf("got %v", got)
	}
}

func TestParseBilling(t *testing.T) {
	if _, err := ParseBilling("weekly"); err == nil {
		t.Error("weekly must be rejected")
	}
	if b, err := ParseBilling("annual"); err != nil || b != Annual {
		t.Error("annual must parse")
	}
}
