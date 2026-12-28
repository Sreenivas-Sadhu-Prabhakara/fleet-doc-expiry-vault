package fleet

import "fmt"

// Indicative statutory validity periods, in months, each named once and used
// nowhere else.
//
// These are the common defaults under the Motor Vehicles Act, 1988 and the
// Central Motor Vehicles Rules, 1989. They are INDICATIVE ONLY: the real period
// varies by vehicle class, by the age of the vehicle, by permit type and by
// state, and the figures themselves change when the rules are amended. Every
// one of them is overridable per fleet, and the vault never treats a suggested
// date as the date on the paper — the owner types in what the certificate
// actually says.
const (
	// InsuranceValidityMonths is a standard annual motor policy. Long-term
	// third-party cover sold with a new vehicle runs longer and should be
	// entered from the policy schedule.
	InsuranceValidityMonths = 12
	// PermitValidityMonths is a goods or passenger permit: five years.
	PermitValidityMonths = 60
	// NationalPermitValidityMonths is the authorisation that lets a national
	// permit run outside its home state: one year at most. A draft of August
	// 2026 would allow five; no final version was found on 22 December 2026.
	// Rule 87, https://cgtransport.gov.in/Notification/CMVR_1989.pdf
	NationalPermitValidityMonths = 12
)

// ValidityPeriod holds the indicative life of a document in months, split
// because several documents run longer the first time they are issued.
//
// A zero value in either field means the vault has no defensible default and
// will not suggest a date: registration, road tax and driving licence validity
// all depend on the vehicle class, the state and the holder's age by too much
// for a guess to be useful.
type ValidityPeriod struct {
	FirstIssueMonths int `json:"firstIssueMonths"`
	RenewalMonths    int `json:"renewalMonths"`
	// ByRule works the period out from the vehicle (periods.go) and leaves both
	// figures at zero. PUC and fitness only. A file saved before the December
	// 2026 law update holds fixed figures instead, and they are kept until the
	// owner takes the rule.
	ByRule bool `json:"byRule,omitempty"`
}

// Known reports whether a default exists for the case asked about.
func (p ValidityPeriod) Known(firstIssue bool) bool { return p.ByRule || p.Months(firstIssue) > 0 }

// Months picks the first-issue or the renewal figure.
func (p ValidityPeriod) Months(firstIssue bool) int {
	if firstIssue {
		return p.FirstIssueMonths
	}
	return p.RenewalMonths
}

// DefaultValidity is the indicative table, built from the named constants.
func DefaultValidity() map[DocKind]ValidityPeriod {
	return map[DocKind]ValidityPeriod{
		KindPUC:     {ByRule: true},
		KindFitness: {ByRule: true},
		KindInsurance: {
			FirstIssueMonths: InsuranceValidityMonths,
			RenewalMonths:    InsuranceValidityMonths,
		},
		KindPermit: {
			FirstIssueMonths: PermitValidityMonths,
			RenewalMonths:    PermitValidityMonths,
		},
		KindNationalPermit: {
			FirstIssueMonths: NationalPermitValidityMonths,
			RenewalMonths:    NationalPermitValidityMonths,
		},
		// No default: these vary too much by state, vehicle class and age.
		KindRC:             {},
		KindRoadTax:        {},
		KindDrivingLicence: {},
	}
}

// ValidityNote explains, in one line, what the default for a kind is based on
// and why it must be checked against the paper.
func ValidityNote(kind DocKind) string {
	switch kind {
	case KindPUC:
		return "Indicative, since 16-11-2026: BS-III and older 3 months; BS-IV 6 months; BS-VI private 3 years up to 6 years old, 1 year up to 10, then 6 months; BS-VI transport 2 years, 1 year and 6 months for the same ages. A certificate issued earlier keeps its printed date."
	case KindInsurance:
		return "Indicative: 12 months. Long-term third-party cover sold with a new vehicle runs longer — enter the date on the policy schedule."
	case KindFitness:
		return "Indicative: a transport vehicle gets 2 years when new, then 2 years on each renewal up to 8 years old and 1 year after that. E-rickshaw or e-cart 3 years on renewal. Private vehicle 15 years when new, then 5 years."
	case KindPermit:
		return "Indicative: 5 years. Permit type and state rules vary. A national permit also needs a yearly authorisation: record it as its own document."
	case KindNationalPermit:
		return "Indicative: 1 year, the longest it is given for. It runs out separately from the permit itself, and without it the vehicle may not leave its home state."
	case KindRC:
		return "No default. Registration runs 15 years for a private vehicle; for a transport vehicle it is renewed alongside fitness. Enter the date on the RC."
	case KindRoadTax:
		return "No default. Motor vehicle tax is a state levy and may be paid quarterly, annually or as a lifetime tax. Enter the date on the receipt."
	case KindDrivingLicence:
		return "No default. Licence validity depends on the class of licence and the holder's age. Enter the date on the licence."
	}
	return ""
}

// SuggestExpiry proposes an expiry date from an issue date and the indicative
// validity table, so the owner is not doing month arithmetic in their head. It
// is a suggestion to be checked against the certificate, never a substitute for
// it, and it returns false when no defensible default exists for that kind.
//
// Month addition clamps to the end of the target month: a document issued on
// 31 August and valid six months runs to 29 February in a leap year and 28
// February otherwise, not into March.
//
// overrides may be nil, in which case DefaultValidity applies.
func SuggestExpiry(kind DocKind, issuedOn Date, firstIssue bool, overrides map[DocKind]ValidityPeriod) (Date, bool) {
	if issuedOn.IsZero() {
		return Date{}, false
	}
	table := overrides
	if table == nil {
		table = DefaultValidity()
	}
	period, ok := table[kind]
	if !ok {
		period = DefaultValidity()[kind]
	}
	months := period.Months(firstIssue)
	if months <= 0 {
		return Date{}, false
	}
	return issuedOn.AddMonths(months), true
}

// SetValidity overrides the indicative validity period for one kind.
func (f *Fleet) SetValidity(kind DocKind, period ValidityPeriod) error {
	if _, err := ParseDocKind(string(kind)); err != nil {
		return err
	}
	if period.ByRule {
		if !kind.HasRule() {
			return fmt.Errorf("%s: this document has no rule to follow, give a number of months", kind.Label())
		}
		period = ValidityPeriod{ByRule: true}
	}
	if period.FirstIssueMonths < 0 || period.RenewalMonths < 0 {
		return fmt.Errorf("%s: a validity period cannot be negative", kind.Label())
	}
	if f.Validity == nil {
		f.Validity = DefaultValidity()
	}
	f.Validity[kind] = period
	return nil
}

// SetBlocking changes whether an expired document of this kind stops a vehicle.
func (f *Fleet) SetBlocking(kind DocKind, blocks bool) error {
	if kind.BelongsToDriver() {
		return fmt.Errorf("%s belongs to a driver, not to a vehicle, so it cannot be in the vehicle blocking policy", kind.Label())
	}
	if _, err := ParseDocKind(string(kind)); err != nil {
		return err
	}
	if f.Blocking == nil {
		f.Blocking = DefaultBlocking()
	}
	f.Blocking[kind] = blocks
	return nil
}
