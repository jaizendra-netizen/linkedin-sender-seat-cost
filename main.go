package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/jaizendra-netizen/linkedin-sender-seat-cost/seatcost"
)

func usage() {
	fmt.Println(`seat-cost: what a number of LinkedIn senders costs on the plans of a comparison page
  seat-cost cost  --senders N [--billing monthly|quarterly|annual]
  seat-cost teams FILE.csv    [--billing ...]     (CSV: team,senders)
  seat-cost rates`)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(2)
}

func printOptions(n int, b seatcost.Billing) error {
	opts, err := seatcost.Options(n, b)
	if err != nil {
		return err
	}
	fmt.Printf("%d senders, billed %s (USD, prices read %s)\n", n, b, seatcost.PricesDate)
	fmt.Printf("%-9s %-28s %12s %12s\n", "vendor", "plan", "per month", "12 months")
	for _, o := range opts {
		fmt.Printf("%-9s %-28s %12.0f %12.0f\n", o.Vendor, o.Plan, o.PerMonth, seatcost.YearCost(o))
		fmt.Printf("          %s\n", o.Basis)
		if o.ContactNote != "" {
			fmt.Printf("          note: %s\n", o.ContactNote)
		}
	}
	fmt.Println("Seats are one input. Email steps, API and MCP differences are on the page:", seatcost.Page)
	return nil
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	senders := fs.Int("senders", 0, "number of LinkedIn senders")
	billing := fs.String("billing", "monthly", "monthly, quarterly or annual")
	switch os.Args[1] {
	case "cost":
		fs.Parse(os.Args[2:])
		b, err := seatcost.ParseBilling(*billing)
		if err != nil {
			fail(err)
		}
		if err := printOptions(*senders, b); err != nil {
			fail(err)
		}
	case "teams":
		if len(os.Args) < 3 {
			fail(fmt.Errorf("teams needs a CSV file"))
		}
		file := os.Args[2]
		fs.Parse(os.Args[3:])
		b, err := seatcost.ParseBilling(*billing)
		if err != nil {
			fail(err)
		}
		f, err := os.Open(file)
		if err != nil {
			fail(err)
		}
		rows, err := csv.NewReader(f).ReadAll()
		if err != nil {
			fail(err)
		}
		fmt.Printf("%-24s %8s %22s %22s\n", "team", "senders", "cheapest Dripify /mo", "cheapest HeyReach /mo")
		for _, r := range rows[1:] {
			n, err := strconv.Atoi(r[1])
			if err != nil {
				fail(fmt.Errorf("bad sender count %q", r[1]))
			}
			opts, err := seatcost.Options(n, b)
			if err != nil {
				fail(err)
			}
			d, okd := seatcost.Cheapest(opts, "Dripify")
			h, okh := seatcost.Cheapest(opts, "HeyReach")
			ds, hs := "n/a", "n/a"
			if okd {
				ds = fmt.Sprintf("%.0f", d.PerMonth)
			}
			if okh {
				hs = fmt.Sprintf("%.0f (%s)", h.PerMonth, h.Plan)
			}
			fmt.Printf("%-24s %8d %22s %22s\n", r[0], n, ds, hs)
		}
		fmt.Println("n/a means the page states no price for that billing (Dripify has no quarterly price on it).")
		fmt.Println("Example teams are made up. Prices read", seatcost.PricesDate)
	case "rates":
		fmt.Println("Per-seat rates as shown on", seatcost.Page, "on", seatcost.PricesDate)
		fmt.Println("Dripify  Pro        $79 monthly, $59 annual, per user (one LinkedIn account each)")
		fmt.Println("Dripify  Advanced   $99 monthly, $79 annual, per user")
		fmt.Println("HeyReach Growth     1-9 senders: $79 monthly, $72 quarterly, $64 yearly, per sender")
		fmt.Println("HeyReach Growth     10-50 senders: $59 monthly, $54 quarterly, $48 yearly, per sender")
		fmt.Println("HeyReach Agency     25 senders: $999 / $900 / $800 a month; 50 senders: $1,399 / $1,260 / $1,120")
		fmt.Println("HeyReach Unlimited  $2,999 / $2,699 / $2,399 a month, fair-use cap of 300 senders")
	default:
		usage()
		os.Exit(2)
	}
}
