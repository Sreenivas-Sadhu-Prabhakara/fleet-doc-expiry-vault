package fleet

import (
	"strings"
	"testing"
	"time"
)

func d(y int, m time.Month, day int) Date { return NewDate(y, m, day) }

// fleetWith holds one vehicle and the default (by-rule) policy.
func fleetWith(t *testing.T, v Vehicle) *Fleet {
	t.Helper()
	f := New()
	if _, err := f.PutVehicle(v); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestPUCPeriodsByRule(t *testing.T) {
	reg := d(2022, time.March, 1) // first registered
	tests := []struct {
		name   string
		v      Vehicle
		issued Date
		want   Date // zero: no suggestion
	}{
		// Last day of the old rule, then the first day of the new one.
		{"BS-III, 15-11-2026, old rule 6 months", Vehicle{BSStage: BS3}, d(2026, 11, 15), d(2027, 5, 15)},
		{"BS-III, 16-11-2026, new rule 3 months", Vehicle{BSStage: BS3}, d(2026, 11, 16), d(2027, 2, 16)},
		{"BS-IV, 15-11-2026, old rule 12 months", Vehicle{BSStage: BS4}, d(2026, 11, 15), d(2027, 11, 15)},
		{"BS-IV, 16-11-2026, new rule 6 months", Vehicle{BSStage: BS4}, d(2026, 11, 16), d(2027, 5, 16)},
		{"BS-VI private, 15-11-2026, old rule 12 months", Vehicle{BSStage: BS6, Use: UsePrivate, FirstRegistered: reg}, d(2026, 11, 15), d(2027, 11, 15)},
		{"BS-VI private up to 6 years, new rule 3 years", Vehicle{BSStage: BS6, Use: UsePrivate, FirstRegistered: reg}, d(2026, 11, 16), d(2029, 11, 16)},
		{"BS-VI transport up to 6 years, 2 years", Vehicle{BSStage: BS6, Use: UseTransport, FirstRegistered: reg}, d(2026, 12, 1), d(2028, 12, 1)},
		{"BS-VI transport exactly 6 years old, still 2 years", Vehicle{BSStage: BS6, Use: UseTransport, FirstRegistered: reg}, d(2028, 3, 1), d(2030, 3, 1)},
		{"BS-VI transport a day over 6 years, 1 year", Vehicle{BSStage: BS6, Use: UseTransport, FirstRegistered: reg}, d(2028, 3, 2), d(2029, 3, 2)},
		{"BS-VI private exactly 10 years old, 1 year", Vehicle{BSStage: BS6, Use: UsePrivate, FirstRegistered: reg}, d(2032, 3, 1), d(2033, 3, 1)},
		{"BS-VI private over 10 years, 6 months", Vehicle{BSStage: BS6, Use: UsePrivate, FirstRegistered: reg}, d(2032, 3, 2), d(2032, 9, 2)},
		{"no BS stage, no suggestion", Vehicle{}, d(2026, 12, 1), Date{}},
		{"BS-VI with no age, no suggestion", Vehicle{BSStage: BS6, Use: UseTransport}, d(2026, 12, 1), Date{}},
		{"BS-VI with no use, no suggestion", Vehicle{BSStage: BS6, FirstRegistered: reg}, d(2026, 12, 1), Date{}},
		{"issued before first registration, no suggestion", Vehicle{BSStage: BS4, FirstRegistered: reg}, d(2021, 1, 1), Date{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.v.RegNo, tc.v.Type = "KA01AB1234", TypeGoods
			f := fleetWith(t, tc.v)
			got, ok, why := f.SuggestExpiry(KindPUC, "KA01AB1234", tc.issued, false)
			if tc.want.IsZero() {
				if ok {
					t.Fatalf("suggested %s, want none (%s)", got, why)
				}
				if why == "" {
					t.Error("no suggestion must say why")
				}
				return
			}
			if !ok || got != tc.want {
				t.Fatalf("got %s (ok %v, %s), want %s", got, ok, why, tc.want)
			}
		})
	}
}

// Renewed within the last 10 days, a certificate runs from the old expiry.
func TestPUCEarlyRenewalRunsFromOldExpiry(t *testing.T) {
	f := fleetWith(t, Vehicle{RegNo: "KA01AB1234", Type: TypeGoods, BSStage: BS4})
	if _, err := f.PutDocument(Document{VehicleRegNo: "KA01AB1234", Kind: KindPUC, IssuedOn: d(2026, 6, 20), ExpiresOn: d(2026, 12, 20)}); err != nil {
		t.Fatal(err)
	}
	got, _, why := f.SuggestExpiry(KindPUC, "KA01AB1234", d(2026, 12, 10), false)
	if got != d(2027, 6, 20) || !strings.Contains(why, "last 10 days") {
		t.Errorf("10 days early: got %s (%s), want 2027-06-20 from the old expiry", got, why)
	}
	got, _, _ = f.SuggestExpiry(KindPUC, "KA01AB1234", d(2026, 12, 9), false)
	if got != d(2027, 6, 9) {
		t.Errorf("11 days early: got %s, want 2027-06-09 from the renewal day", got)
	}
}

func TestFitnessPeriodsByRule(t *testing.T) {
	reg := d(2020, time.January, 10)
	tr := Vehicle{Use: UseTransport, FirstRegistered: reg}
	tests := []struct {
		name   string
		v      Vehicle
		issued Date
		first  bool
		want   Date
	}{
		{"new transport vehicle, 2 years", tr, d(2020, 1, 10), true, d(2022, 1, 10)},
		{"renewal at exactly 8 years old, 2 years", tr, d(2028, 1, 10), false, d(2030, 1, 10)},
		{"renewal a day past 8 years, 1 year", tr, d(2028, 1, 11), false, d(2029, 1, 11)},
		{"renewal on 05-04-2022, 2 years", tr, d(2022, 4, 5), false, d(2024, 4, 5)},
		{"renewal on 04-04-2022, before the 2/1 split: none", tr, d(2022, 4, 4), false, Date{}},
		{"e-rickshaw renewal, 3 years", Vehicle{Use: UseERickshaw, FirstRegistered: reg}, d(2026, 6, 1), false, d(2029, 6, 1)},
		{"private, new, from 08-05-2026: 15 years", Vehicle{Use: UsePrivate}, d(2026, 5, 8), true, d(2041, 5, 8)},
		{"private renewal on 08-05-2026: 5 years", Vehicle{Use: UsePrivate}, d(2026, 5, 8), false, d(2031, 5, 8)},
		{"private renewal on 07-05-2026: none", Vehicle{Use: UsePrivate}, d(2026, 5, 7), false, Date{}},
		{"transport renewal with no age: none", Vehicle{Use: UseTransport}, d(2026, 6, 1), false, Date{}},
		{"no use given: none", Vehicle{FirstRegistered: reg}, d(2026, 6, 1), false, Date{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.v.RegNo, tc.v.Type = "KA01AB1234", TypeGoods
			f := fleetWith(t, tc.v)
			got, ok, why := f.SuggestExpiry(KindFitness, "KA01AB1234", tc.issued, tc.first)
			if tc.want.IsZero() {
				if ok || why == "" {
					t.Fatalf("got %s (ok %v), want no suggestion with a reason (%q)", got, ok, why)
				}
				return
			}
			if !ok || got != tc.want {
				t.Fatalf("got %s (ok %v, %s), want %s", got, ok, why, tc.want)
			}
		})
	}
}

// A file saved before the update holds the old fixed defaults. They stay saved
// and are named as out of date until the owner takes the rule, but a saved
// figure never suggests a later date than the rule gives, and is not used when
// the rule cannot be worked out to check it.
func TestSavedOldDefaultsAreKeptAndNamed(t *testing.T) {
	f := fleetWith(t, Vehicle{RegNo: "KA01AB1234", Type: TypeGoods, BSStage: BS3})
	f.Validity[KindPUC] = ValidityPeriod{FirstIssueMonths: 12, RenewalMonths: 6}
	f.Validity[KindFitness] = ValidityPeriod{FirstIssueMonths: 24, RenewalMonths: 10}

	got, ok, why := f.SuggestExpiry(KindPUC, "KA01AB1234", d(2026, 12, 1), false)
	if !ok || got != d(2027, 3, 1) {
		t.Fatalf("a BS-III truck's PUC renewed on 01-12-2026 runs 3 months, not the saved 6: got %s (%s)", got, why)
	}
	if !strings.Contains(why, "saved period of 6 months") || !strings.Contains(why, "3 months") {
		t.Errorf("why = %q, want the saved figure named as not used, beside the rule", why)
	}
	if _, err := f.PutVehicle(Vehicle{RegNo: "KA01CD5678", Type: TypeGoods}); err != nil {
		t.Fatal(err)
	}
	if _, ok, why := f.SuggestExpiry(KindPUC, "KA01CD5678", d(2026, 12, 1), false); ok || !strings.Contains(why, "BS stage") {
		t.Errorf("with no BS stage the saved 6 months cannot be checked and must not be suggested: ok %v, %q", ok, why)
	}
	if _, err := f.PutVehicle(Vehicle{RegNo: "KA01EF9012", Type: TypeGoods, Use: UseTransport, FirstRegistered: d(2022, 1, 1)}); err != nil {
		t.Fatal(err)
	}
	if got, ok, _ := f.SuggestExpiry(KindFitness, "KA01EF9012", d(2026, 12, 1), false); !ok || got != d(2027, 10, 1) {
		t.Errorf("a saved figure shorter than the rule (10 months against 2 years) is the owner's and stays in use: got %s", got)
	}

	out := f.OutdatedValidity()
	if len(out) != 2 {
		t.Fatalf("OutdatedValidity = %+v, want PUC and fitness", out)
	}
	if out[0].Kind != KindFitness || !strings.Contains(out[0].Message, "your own figure") {
		t.Errorf("fitness at 24/10 is the owner's own figure: %+v", out[0])
	}
	if out[1].Kind != KindPUC || !strings.Contains(out[1].Message, "old default") || !strings.Contains(out[1].Message, "16-11-2026") {
		t.Errorf("PUC at 12/6 is the old default, out of date since 16-11-2026: %+v", out[1])
	}

	if err := f.SetValidity(KindPUC, ValidityPeriod{ByRule: true, RenewalMonths: 6}); err != nil {
		t.Fatal(err)
	}
	if f.Validity[KindPUC] != (ValidityPeriod{ByRule: true}) {
		t.Errorf("taking the rule must drop the fixed figures: %+v", f.Validity[KindPUC])
	}
	if len(f.OutdatedValidity()) != 1 {
		t.Error("PUC follows the rule now and must no longer be named")
	}
	if err := f.SetValidity(KindInsurance, ValidityPeriod{ByRule: true}); err == nil {
		t.Error("insurance has no rule to follow")
	}
	if len(New().OutdatedValidity()) != 0 {
		t.Error("a new fleet holds nothing out of date")
	}
}
