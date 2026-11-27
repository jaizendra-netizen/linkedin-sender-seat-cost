// Package seatcost prices LinkedIn sending seats from the plan prices stated on
// https://www.onegtmlab.dev/tool-directory/compare/dripify-vs-heyreach
// (US dollars, read 25 Oct 2026). Check each vendor's own pricing before you buy.
package seatcost

import (
	"errors"
	"fmt"
	"sort"
)

const PricesDate = "25 Oct 2026"
const Page = "https://www.onegtmlab.dev/tool-directory/compare/dripify-vs-heyreach"

type Billing string

const (
	Monthly   Billing = "monthly"
	Quarterly Billing = "quarterly"
	Annual    Billing = "annual"
)

func ParseBilling(s string) (Billing, error) {
	switch Billing(s) {
	case Monthly, Quarterly, Annual:
		return Billing(s), nil
	}
	return "", fmt.Errorf("billing must be monthly, quarterly or annual, got %q", s)
}

// Option is one way to buy seats for a number of senders.
type Option struct {
	Vendor      string
	Plan        string
	PerMonth    float64 // monthly equivalent for the whole team, at the chosen billing
	Basis       string  // how the page states it
	ContactNote string  // set when the page says to contact sales
}

// per-seat prices by billing; a zero means the page does not state that billing for the plan
type seatPrice struct{ monthly, quarterly, annual float64 }

func (p seatPrice) at(b Billing) float64 {
	switch b {
	case Quarterly:
		return p.quarterly
	case Annual:
		return p.annual
	}
	return p.monthly
}

var (
	dripifyPro      = seatPrice{79, 0, 59}
	dripifyAdvanced = seatPrice{99, 0, 79}
	heyGrowth1to9   = seatPrice{79, 72, 64}
	heyGrowth10to50 = seatPrice{59, 54, 48}
	heyAgency25     = seatPrice{999, 900, 800}    // bundle price for 25 senders
	heyAgency50     = seatPrice{1399, 1260, 1120} // bundle price for 50 senders
	heyUnlimited    = seatPrice{2999, 2699, 2399} // fair-use cap of 300 senders
)

// Options lists every plan on the page that can cover the given number of senders.
func Options(senders int, b Billing) ([]Option, error) {
	if senders < 1 {
		return nil, errors.New("senders must be at least 1")
	}
	var out []Option
	n := float64(senders)
	for _, d := range []struct {
		plan string
		p    seatPrice
	}{{"Pro", dripifyPro}, {"Advanced", dripifyAdvanced}} {
		price := d.p.at(b)
		if price == 0 {
			continue // the page states no quarterly price for Dripify
		}
		o := Option{Vendor: "Dripify", Plan: d.plan, PerMonth: price * n,
			Basis: fmt.Sprintf("$%.0f per user a month x %d users (one LinkedIn account per seat)", price, senders)}
		if senders >= 10 {
			o.ContactNote = "the page says Dripify asks you to contact sales from 10 seats; this is the per-seat rate multiplied out"
		}
		out = append(out, o)
	}
	if senders <= 9 {
		price := heyGrowth1to9.at(b)
		out = append(out, Option{Vendor: "HeyReach", Plan: "Growth", PerMonth: price * n,
			Basis: fmt.Sprintf("$%.0f per sender a month x %d senders; teammates and clients are free", price, senders)})
	} else if senders <= 50 {
		price := heyGrowth10to50.at(b)
		out = append(out, Option{Vendor: "HeyReach", Plan: "Growth (10 to 50 senders)", PerMonth: price * n,
			Basis: fmt.Sprintf("$%.0f per sender a month x %d senders", price, senders)})
	}
	if senders <= 25 {
		out = append(out, Option{Vendor: "HeyReach", Plan: "Agency (25 senders)", PerMonth: heyAgency25.at(b),
			Basis: "bundle of 25 senders at one price"})
	}
	if senders <= 50 {
		out = append(out, Option{Vendor: "HeyReach", Plan: "Agency (50 senders)", PerMonth: heyAgency50.at(b),
			Basis: "bundle of 50 senders at one price"})
	}
	if senders <= 300 {
		out = append(out, Option{Vendor: "HeyReach", Plan: "Unlimited", PerMonth: heyUnlimited.at(b),
			Basis: "unlimited senders under a fair-use cap of 300"})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].PerMonth < out[j].PerMonth })
	if len(out) == 0 {
		return nil, errors.New("no plan on the page covers that many senders; ask the vendors")
	}
	return out, nil
}

// Cheapest returns the cheapest option of one vendor, or false if that vendor has none.
func Cheapest(opts []Option, vendor string) (Option, bool) {
	for _, o := range opts {
		if o.Vendor == vendor {
			return o, true
		}
	}
	return Option{}, false
}

// YearCost is twelve months at the chosen billing (an annual price is the monthly rate when paid for the year up front).
func YearCost(o Option) float64 { return o.PerMonth * 12 }
