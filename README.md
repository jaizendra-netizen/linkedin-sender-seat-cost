# linkedin-sender-seat-cost

A small Go command-line calculator for one question from the comparison
[Dripify vs HeyReach](https://www.onegtmlab.dev/tool-directory/compare/dripify-vs-heyreach):
what does a given number of LinkedIn sending accounts cost on each plan?

The page explains the billing models: Dripify charges per user, one LinkedIn account per seat, so five reps need five seats;
HeyReach charges per LinkedIn sender (teammates, VAs and clients are free), drops the per-sender rate from 10 senders, and
sells Agency bundles of 25 or 50 senders and an Unlimited plan under a fair-use cap of 300 senders. This tool multiplies those
rates out and ranks every plan that can cover your team.

All prices are the ones that page states, **read 25 Oct 2026 (US dollars)**. Vendors change prices, so check their own pricing
before you buy. Go 1.21 or later, no dependencies.

## Use

```bash
go run . cost --senders 12 --billing annual
go run . cost --senders 5                       # monthly billing is the default
go run . teams examples/teams.csv --billing quarterly
go run . rates                                  # the per-seat rates the tool uses
```

- Billing is `monthly`, `quarterly` or `annual`. The page states a quarterly price for HeyReach only; the tool reports Dripify as
  `n/a` rather than guess.
- The 12-month column is the monthly equivalent times twelve, so it can differ by a few dollars from a vendor's own yearly total.
- The page says Dripify asks you to contact sales for 10 or more seats; from 10 seats the tool still prints the per-seat rate
  multiplied out and adds that note.
- Above 300 senders no HeyReach plan on the page applies.

## Test

```bash
go test ./...
```

The tests cover each rate the page states, the switch to the 10-to-50 sender rate, the Agency bundles taking over when cheaper,
the Unlimited cap and the quarterly gap. Team sizes in `examples/` are made up. Price per seat is one input; email steps, API,
MCP and webhooks are covered on the page. MIT licensed.
