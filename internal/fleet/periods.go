package fleet

import "fmt"

// The two periods that follow a rule about the vehicle instead of one figure.
// Every number and start date is kept here and nowhere else.
//
// PUC certificate, Central Motor Vehicles Rules 1989, rule 115(7) and (7A).
//   - From 16 November 2026: Central Motor Vehicles (Sixteenth Amendment)
//     Rules 2026, G.S.R. 991(E), dated 13 November 2026, in force on
//     publication; press gives 16 November as the day it took effect.
//     https://www.scconline.com/blog/post/2026/11/21/puc-certificate-validity-bs-vi-vehicles-cmv-rules-2026/
//     https://teamleaseregtech.com/updates/article/61438/central-motor-vehicles-sixteenth-amendment-rules-2026/
//   - Before that: six months, or twelve for a vehicle made to BS-IV or BS-VI
//     (proviso inserted by G.S.R. 103(E), 23 February 2012).
//     https://indiankanoon.org/doc/37034487/
//
// Certificate of fitness, rule 62(1).
//   - Transport vehicles, clauses (a) and (b): two years when new; on renewal
//     two years up to eight years old, one year when older. G.S.R. 663(E),
//     12 September 2023, restating G.S.R. 272(E), 5 April 2022.
//     https://egazette.gov.in/WriteReadData/2023/248660.pdf
//   - Private vehicles, clauses (e) and (f): fifteen years when new, five on
//     renewal. G.S.R. 349(E), 8 May 2026.
//     https://egazette.gov.in/WriteReadData/2026/272469.pdf
//   - E-rickshaws and e-carts, clause (ba): three years on renewal. Read in one
//     older consolidated copy only. https://indiankanoon.org/doc/21520809/
var (
	pucNewRulesFrom       = Date{Year: 2026, Month: 11, Day: 16}
	fitnessTransportFrom  = Date{Year: 2022, Month: 4, Day: 5} // sources disagree on what applied before
	fitnessNonTransportOn = Date{Year: 2026, Month: 5, Day: 8}
)

const (
	pucEarlyRenewalDays = 10 // renewed this close to expiry, a certificate runs from the old expiry

	pucBS3Months    = 3
	pucBS4Months    = 6
	pucOldMonths    = 6  // before 16 November 2026
	pucOldBS4Months = 12 // before 16 November 2026, BS-IV and BS-VI

	// FitnessNewTransportValidityMonths is the first certificate of fitness for
	// a new transport vehicle.
	FitnessNewTransportValidityMonths = 24
	fitnessYoungMonths                = 24
	fitnessOldMonths                  = 12
	fitnessYoungYears                 = 8
	fitnessERickshawMonths            = 36
	fitnessPrivateNewMonths           = 15 * 12
	fitnessPrivateMonths              = 5 * 12
)

// HasRule reports whether a kind's period follows a rule about the vehicle.
func (k DocKind) HasRule() bool { return k == KindPUC || k == KindFitness }

// olderThan reports whether the vehicle is past its nth birthday on a day.
func (v Vehicle) olderThan(years int, on Date) bool {
	return on.After(v.FirstRegistered.AddMonths(years * 12))
}

// ruleMonths is the period the rule gives this vehicle for a certificate issued
// on issuedOn. Zero means it cannot be worked out, and why says what is missing.
func ruleMonths(kind DocKind, v Vehicle, issuedOn Date, firstIssue bool) (months int, why string) {
	if !v.FirstRegistered.IsZero() && issuedOn.Before(v.FirstRegistered) {
		return 0, fmt.Sprintf("The issue date is before the vehicle was first registered (%s). Check both dates.", v.FirstRegistered.Pretty())
	}
	if kind == KindPUC {
		return pucMonths(v, issuedOn)
	}
	return fitnessMonths(v, issuedOn, firstIssue)
}

func pucMonths(v Vehicle, issuedOn Date) (int, string) {
	if v.Use == UseERickshaw {
		return 0, "No suggestion for an e-rickshaw or e-cart: the PUC table goes by a fuel-burning engine's BS stage."
	}
	if v.BSStage == "" {
		return 0, "The period depends on the vehicle's BS stage. Add it under Vehicles (it is on the RC), or enter the date printed on the certificate."
	}
	if issuedOn.Before(pucNewRulesFrom) {
		if v.BSStage == BS3 {
			return pucOldMonths, "6 months, the rule until 15-11-2026 for BS-III and older."
		}
		return pucOldBS4Months, "12 months, the rule until 15-11-2026 for " + v.BSStage.Label() + "."
	}
	switch v.BSStage {
	case BS3:
		return pucBS3Months, "3 months, for BS-III and older since 16-11-2026."
	case BS4:
		return pucBS4Months, "6 months, for BS-IV since 16-11-2026."
	}
	if v.Use == "" || v.FirstRegistered.IsZero() {
		return 0, "For a BS-VI vehicle the period depends on its age and on whether it is private or transport. Add the date of first registration and the use under Vehicles, or enter the date printed on the certificate."
	}
	switch {
	case v.olderThan(10, issuedOn):
		return 6, "6 months, for a BS-VI vehicle more than 10 years old since 16-11-2026."
	case v.olderThan(6, issuedOn):
		return 12, "1 year, for a BS-VI vehicle more than 6 and up to 10 years old since 16-11-2026."
	case v.Use == UsePrivate:
		return 36, "3 years, for a private BS-VI vehicle up to 6 years old since 16-11-2026."
	}
	return 24, "2 years, for a BS-VI transport vehicle up to 6 years old since 16-11-2026."
}

func fitnessMonths(v Vehicle, issuedOn Date, firstIssue bool) (int, string) {
	switch {
	case v.Use == "":
		return 0, "The period depends on the vehicle's use and age. Add both under Vehicles, or enter the date printed on the certificate."
	case v.Use == UsePrivate && issuedOn.Before(fitnessNonTransportOn):
		return 0, "Private vehicles got their own fitness periods on 08-05-2026. Enter the date printed on the paper."
	case v.Use == UsePrivate && firstIssue:
		return fitnessPrivateNewMonths, "15 years, for a new private vehicle since 08-05-2026."
	case v.Use == UsePrivate:
		return fitnessPrivateMonths, "5 years, for a private vehicle's renewal since 08-05-2026."
	case firstIssue:
		return FitnessNewTransportValidityMonths, "2 years, for a new transport vehicle."
	case issuedOn.Before(fitnessTransportFrom):
		return 0, "A certificate renewed before 05-04-2022 has run out by now. Enter the date printed on the current one."
	case v.Use == UseERickshaw:
		return fitnessERickshawMonths, "3 years, for an e-rickshaw or e-cart. This was read in one older copy of the rule only, so check it."
	case v.FirstRegistered.IsZero():
		return 0, "A renewal lasts 2 years up to 8 years old and 1 year after that. Add the date of first registration under Vehicles, or enter the date printed on the certificate."
	case v.olderThan(fitnessYoungYears, issuedOn):
		return fitnessOldMonths, "1 year, because the vehicle is more than 8 years old."
	}
	return fitnessYoungMonths, "2 years, because the vehicle is up to 8 years old."
}

// shortestRuleMonths is the shortest period the rule gives any vehicle, so a
// saved figure no longer than it cannot run past the rule even when the
// vehicle's facts are missing.
func shortestRuleMonths(kind DocKind, firstIssue bool) int {
	switch {
	case kind == KindPUC:
		return pucBS3Months
	case firstIssue:
		return FitnessNewTransportValidityMonths
	}
	return fitnessOldMonths
}

// SuggestExpiry proposes an expiry date for one vehicle's or driver's document,
// and says what it is based on. For PUC and fitness it follows the rule, unless
// this fleet holds its own fixed figures; those are then used as they stand,
// with the rule's answer beside them.
func (f *Fleet) SuggestExpiry(kind DocKind, regNo string, issuedOn Date, firstIssue bool) (on Date, ok bool, why string) {
	if issuedOn.IsZero() {
		return Date{}, false, "Enter the issue date first."
	}
	v, _ := f.Vehicle(regNo)
	period := f.Validity[kind]
	notUsed := ""
	if !period.ByRule {
		on, ok = SuggestExpiry(kind, issuedOn, firstIssue, f.Validity)
		if !ok {
			return Date{}, false, "No period is set for this document. Enter the date from the paper."
		}
		saved := period.Months(firstIssue)
		why = fmt.Sprintf("Your saved period of %d months.", saved)
		if !kind.HasRule() {
			return on, true, why
		}
		// A saved figure may be shorter than the rule, never longer: a file
		// saved before the update holds the old 6-month PUC default, which
		// would run a BS-III certificate 3 months past its legal expiry.
		months, rule := ruleMonths(kind, v, issuedOn, firstIssue)
		if (months > 0 && saved <= months) || (months == 0 && saved <= shortestRuleMonths(kind, firstIssue)) {
			if months != saved {
				why += " The current rule says: " + rule
			}
			return on, true, why
		}
		if months == 0 {
			notUsed = fmt.Sprintf("Your saved period of %d months is not used: it cannot be checked against the rule. ", saved)
		} else {
			notUsed = fmt.Sprintf("Your saved period of %d months is not used: it runs past the rule. ", saved)
		}
	}
	months, why := ruleMonths(kind, v, issuedOn, firstIssue)
	why = notUsed + why
	if months == 0 {
		return Date{}, false, why
	}
	from := issuedOn
	if kind == KindPUC && !issuedOn.Before(pucNewRulesFrom) {
		for _, d := range f.VehicleDocuments(regNo) {
			if left := DaysBetween(issuedOn, d.ExpiresOn); d.Kind == KindPUC && left > 0 && left <= pucEarlyRenewalDays {
				from = d.ExpiresOn
				why += " Counted from " + from.Pretty() + ", when the certificate on file runs out, because it was renewed in the last 10 days."
			}
		}
	}
	return from.AddMonths(months), true, why
}

// pre2026Defaults are the fixed figures this tool shipped as defaults before
// the December 2026 law update, with the day each stopped being right. A fleet
// file saved earlier still holds them; they are never changed without the
// owner, only named (OutdatedValidity) until the owner takes the rule.
var pre2026Defaults = map[DocKind]struct {
	period ValidityPeriod
	since  Date
	what   string
}{
	KindPUC: {ValidityPeriod{FirstIssueMonths: 12, RenewalMonths: 6}, pucNewRulesFrom,
		"12 months for a new vehicle, then 6 months, already short for BS-IV and BS-VI, which had 12"},
	KindFitness: {ValidityPeriod{FirstIssueMonths: 24, RenewalMonths: 12}, fitnessTransportFrom,
		"2 years when new, then 1 year on every renewal"},
}

// Outdated names a saved fixed period for a document whose period now follows
// a rule about the vehicle.
type Outdated struct {
	Kind    DocKind `json:"kind"`
	Message string  `json:"message"`
}

// OutdatedValidity lists the PUC and fitness periods this fleet still holds as
// fixed figures. A figure that is this tool's old default is named as out of
// date, with the day it stopped being right; any other figure is the owner's
// own and is only pointed at the rule.
func (f *Fleet) OutdatedValidity() []Outdated {
	var out []Outdated
	basis := map[DocKind]string{KindPUC: "BS stage, use and age", KindFitness: "use and age"}
	for _, kind := range AllKinds() {
		saved, ok := f.Validity[kind]
		if !kind.HasRule() || !ok || saved.ByRule {
			continue
		}
		msg := fmt.Sprintf("Your saved %s period is a fixed %d months when new and %d on renewal, your own figure. The rule now goes by the vehicle's %s.",
			kind.Label(), saved.FirstIssueMonths, saved.RenewalMonths, basis[kind])
		if old := pre2026Defaults[kind]; saved == old.period {
			msg = fmt.Sprintf("Your saved %s period (%s) is this tool's old default, and has been out of date since %s. The rule now goes by the vehicle's %s.",
				kind.Label(), old.what, old.since.Pretty(), basis[kind])
		}
		out = append(out, Outdated{Kind: kind, Message: msg})
	}
	return out
}
