package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

func TestMetricCommand(t *testing.T) {
	client := at(t, today)
	// The app began on this day, whatever day the test runs on.
	if _, err := db.Table("settings").WhereEq("key", "started").Update(client.Context(), db.Values{"value": "2026-12-29T04:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	metric := func() *laraveltest.CommandResult { return client.Command("metric").AssertSuccessful() }
	metric().AssertOutputContains("Nothing is entered").AssertOutputMissing("%")

	pool := addPool(t, client, "Secret pool", "", "", "")
	metric().AssertOutputContains("No cycle has ended yet. The first one ends on 24 Feb 2027").AssertOutputMissing("%")
	travel(t, client, "2027-03-01")
	metric().AssertOutputContains("Cycle 25 Jan to 24 Feb").AssertOutputContains("Kept up to date: nothing was asked in this cycle").AssertOutputMissing("%")

	travel(t, client, "2027-02-01")
	kept := addBill(t, client, "Secret water", "2027-02-05", fields{"amount": "1234.56", "note": "Secret note"})
	tick(t, client, kept, "2027-02-05")
	addBill(t, client, "Secret rent", "2027-02-06", nil)
	gym := addBill(t, client, "Secret gym", "2027-02-01", fields{"pays": "auto"})
	press(t, client, billPage(client, gym).Stage.NotPaid)
	tick(t, client, gym, "2027-02-01")
	put(t, client, pool, "777.77", false)
	travel(t, client, "2027-03-01")
	metric().AssertOutputContains("Kept up to date: 1 of 2 (50%)").
		AssertOutputContains("Bills: 1 of 2").AssertOutputContains("Pools: 0 of 0").
		AssertOutputContains("Payments: 1 on time, 0 late, 1 missed").
		AssertOutputContains("Pools with nothing to put in: 1, of which 1 got money or a corrected balance").
		AssertOutputMissing("Secret").AssertOutputMissing("1,234").AssertOutputMissing("777").AssertOutputMissing("MYR")
}
