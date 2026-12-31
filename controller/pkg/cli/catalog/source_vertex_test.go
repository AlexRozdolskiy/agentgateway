package catalog

import (
	"os"
	"strings"
	"testing"
	"time"

	"istio.io/istio/pilot/test/util"
)

func TestVertexPricing(t *testing.T) {
	// Relevant tables from Google's pricing page, with presentation attributes removed.
	f, err := os.Open("testdata/vertex-pricing.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cat, _, err := vertexParsePricing(f, time.Date(2026, time.September, 24, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if err := cat.Validate(); err != nil {
		t.Fatal(err)
	}
	got, err := marshalCatalog(cat, true)
	if err != nil {
		t.Fatal(err)
	}
	util.CompareContent(t, got, "testdata/vertex-pricing.golden.json")
}

func TestVertexPricingKeepsLaterScheduleWhenPriceReturns(t *testing.T) {
	page := `
<table><tr><th>Model</th><th>Type</th><th>Region</th><th>Price (/1M tokens) with Priority</th></tr>
<tr><td>Gemini Dated through December 31, 2026</td><td>Input (text)</td><td>Global</td><td>$1.00</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$2.00</td></tr>
<tr><td>Gemini Dated starting January 1, 2027</td><td>Input (text)</td><td>Global</td><td>$3.00</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$4.00</td></tr>
<tr><td>Gemini Dated starting February 1, 2027</td><td>Input (text)</td><td>Global</td><td>$1.00</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$2.00</td></tr>
</table>
<table><tr><th>Model</th><th>Type</th><th>Region</th><th>Price (/1M tokens) with Flex/Batch</th></tr>
<tr><td>Gemini Dated through December 31, 2026</td><td>Input (text)</td><td>Global</td><td>$0.50</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$1.00</td></tr>
<tr><td>Gemini Dated starting January 1, 2027</td><td>Input (text)</td><td>Global</td><td>$1.50</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$2.00</td></tr>
<tr><td>Gemini Dated starting February 1, 2027</td><td>Input (text)</td><td>Global</td><td>$0.50</td></tr>
<tr><td></td><td>Text output (response and reasoning)</td><td>Global</td><td>$1.00</td></tr>
</table>`
	cat, _, err := vertexParsePricing(strings.NewReader(page), time.Date(2026, time.September, 24, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	model := cat.Providers[vertexProviderID].Models["gemini-dated"]
	if len(model.Schedules) != 2 {
		t.Fatalf("schedules = %+v, want January then February", model.Schedules)
	}
	if model.Schedules[0].EffectiveFrom != "2027-01-01" || model.Schedules[1].EffectiveFrom != "2027-02-01" {
		t.Fatalf("schedule dates = %q, %q", model.Schedules[0].EffectiveFrom, model.Schedules[1].EffectiveFrom)
	}
	priority := func(schedule PriceSchedule) Rates {
		t.Helper()
		for _, tier := range schedule.Tiers {
			if tier.ServiceTier == "priority" {
				return tier.Rates
			}
		}
		t.Fatalf("missing priority tier in %+v", schedule)
		return Rates{}
	}
	if got := priority(model.Schedules[0]).Input; got != "3.00" {
		t.Fatalf("January priority input = %q, want 3.00", got)
	}
	if got := priority(model.Schedules[1]).Input; got != "1.00" {
		t.Fatalf("February priority input = %q, want 1.00", got)
	}
}
