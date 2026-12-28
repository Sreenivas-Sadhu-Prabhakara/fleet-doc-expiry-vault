# Fleet Document Expiry Vault

**Vehicle document expiry tracker for small transport fleets.** A single Go binary
that keeps every RC, insurance policy, fitness certificate, permit, PUC
certificate, road tax receipt and driving licence in one place on your own
machine, and answers the question that matters before the vehicle leaves the
yard: **can this vehicle run today?**

One expired document makes a vehicle illegal to run and voids its insurance.
Most small fleets track this on paper and find out at a checkpoint.

It is part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/),
free and open-source tools for micro and small businesses.

## What it does

- **Can this vehicle run today?** One vehicle, one answer. When the answer is
  no, it names exactly which documents are in the way and how many days each is
  overdue.
- **Fleet board sorted by urgency** — every document across every vehicle and
  driver, expired first (longest overdue at the top), then soonest to expire, in
  red, amber and green.
- **Three reminder tiers** — 30, 15 and 3 days before expiry.
- **Driver licence list** — a licence belongs to the person, not the lorry.
- **Scan references** — record where each certificate is kept on your own
  machine. No file is ever uploaded.
- **Suggested expiry dates** from the issue date and the usual validity period,
  clamped to month ends, always yours to overrule.
- **Printable renewal checklists** — what to take to the RTO, the testing
  station or the insurer for each document.
- **CSV import and export** of the whole book, so your records are never locked
  inside the tool.

## Who it's for

Small fleet owners and transport contractors in India running anything from two
vehicles to a couple of dozen. It is not a telematics system and does not track
where your vehicles are. It tracks paper.

## The rule it implements

Under the **Motor Vehicles Act, 1988** and the **Central Motor Vehicles Rules,
1989**, a vehicle on a public road must be able to produce a valid set of
documents. Four of them stop the vehicle outright when they lapse, and the tool
blocks on them by default:

| Document | Why it stops the vehicle |
| --- | --- |
| Insurance | Third-party cover is compulsory under section 146 of the Act. An expired policy means any claim falls on you personally. |
| Certificate of fitness (CF) | Required for a transport vehicle under section 56. |
| Permit | Required under section 66 for a goods or passenger vehicle used for hire or reward. |
| PUC certificate | Required under rule 115 of the CMVR. |

**Registration (RC)** and **road tax** are recorded and reported but do not stop
the vehicle by default — an expired RC or an unpaid tax demand is a penalty and
a renewal job rather than a roadside immobilisation. All six are switches you
can change, because vehicle classes differ: a carriage exempt from a permit
under section 66 should not be grounded by a missing one.

A document counts as valid through the whole of its expiry date — "valid upto
31-03-2027" includes 31 March — so the expiry day itself is amber and the
morning after is red.

## Install and run

One binary, no dependencies, no installer. With Go 1.25 or newer:

```sh
git clone https://github.com/sreenivas-sadhu-prabhakara/fleet-doc-expiry-vault
cd fleet-doc-expiry-vault

# run it straight away
go run .

# or build the binary once and keep it
go build -o fleet-doc-expiry-vault .
./fleet-doc-expiry-vault
```

Then open <http://127.0.0.1:8080> in a browser on the same machine.

| Flag | Default | What it does |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on. Loopback only unless you deliberately change it. |
| `-data` | `./fleet-doc-expiry-vault-data.json` | Path to the local data file. |

Stop it with Ctrl-C.

## Where your data is stored

In one JSON file, wherever `-data` points. It is plain text you can open in any
editor, and it is written atomically — to a temporary file that is then renamed
over the old one — so a crash or a full disk leaves your previous good file
intact rather than a half-written one. The file is created with owner-only
permissions.

That file is the whole system. Back it up by copying it; move it to another
machine by copying it. There is no account, no database, no sync and no cloud.

The binary makes **no outbound network connections of any kind**: no telemetry,
no analytics, no update check, no fonts or scripts fetched from anywhere. The
one socket it opens is the local one it serves the interface on.

## Indicative validity periods

The tool can suggest an expiry date from an issue date. It never changes a date
already saved: the date printed on the paper always wins. Fixed figures are named
constants in `internal/fleet/validity.go`; the PUC and fitness periods, which go
by the vehicle, are in `internal/fleet/periods.go`, with each source and start
date beside the figure. For those two, add the vehicle's use, BS stage and date
of first registration (all on the RC). If one is missing, the tool suggests no
date rather than guess.

| Document | Period the tool suggests | In force from | Source (checked 22 and 28 December 2026) |
| --- | --- | --- | --- |
| PUC certificate | BS-III or older 3 months; BS-IV 6 months; BS-VI private 3 years up to 6 years old, 1 year over 6 to 10, 6 months over 10; BS-VI transport 2 years, 1 year, 6 months for the same ages. Age runs from first registration. Renewed in the last 10 days before expiry, the new certificate runs from the old expiry. | 16-11-2026 (G.S.R. 991(E), CMV (Sixteenth Amendment) Rules 2026, in force on publication). Sources differ on that day: SCC Online gives 13-11-2026, TeamLease 16-11-2026; the Gazette copy was not read. A certificate issued 13 to 15-11-2026 gets the old period here, so go by its printed date | https://teamleaseregtech.com/updates/article/61438/central-motor-vehicles-sixteenth-amendment-rules-2026/ , https://www.scconline.com/blog/post/2026/11/21/puc-certificate-validity-bs-vi-vehicles-cmv-rules-2026/ |
| PUC certificate, issued before 16-11-2026 | 6 months; 12 months for BS-IV and BS-VI (rule 115(7) proviso, G.S.R. 103(E) of 2012) | until 15-11-2026 | https://indiankanoon.org/doc/37034487/ |
| Certificate of fitness, transport vehicle | New: 2 years. Renewal: 2 years up to 8 years old, 1 year when older (rule 62(1)(b)) | 05-04-2022 (G.S.R. 272(E)), restated by G.S.R. 663(E) of 12-09-2023 | https://egazette.gov.in/WriteReadData/2023/248660.pdf |
| Certificate of fitness, e-rickshaw or e-cart | 3 years on renewal (rule 62(1)(ba)). Read in one older consolidated copy only: check it | not found | https://indiankanoon.org/doc/21520809/ |
| Certificate of fitness, private vehicle | New: 15 years. Renewal: 5 years | 08-05-2026 (G.S.R. 349(E), CMV (Sixth Amendment) Rules 2026) | https://egazette.gov.in/WriteReadData/2026/272469.pdf |
| National permit authorisation (Form 47; applied for on Form 46) | 12 months, the most it is given for. A draft of August 2026 would allow 5 years; no final version was found | older consolidated rule 87 | https://cgtransport.gov.in/Notification/CMVR_1989.pdf |
| Permit (the base permit) | 60 months | | indicative; permit type and state vary |
| Insurance | 12 months | | indicative; long-term cover sold with a new vehicle runs longer |
| Registration, road tax, driving licence | no default | | |

The renewal checklists also say, for fitness, permit, national permit,
registration and licence renewals, that unpaid e-challans block licence and
registration services (rule 167 as replaced by the CMV (Third Amendment) Rules
2026, from January 2026:
https://teamleaseregtech.com/updates/article/52088/central-motor-vehicles-third-amendment-rules-2026/),
and, for fitness and permits, that an unpaid toll blocks a national permit, a
fitness renewal and a no-objection certificate (CMV (Second Amendment) Rules
2026: https://pib.gov.in/PressReleasePage.aspx?PRID=2216507, which returned 403
when checked). No numbered application form for a fitness renewal was found, so
the fitness checklist prints none; the certificate you receive is Form 38.

### If you used the tool before the December 2026 update

Your settings file keeps the periods it was saved with. If it still holds this
tool's old defaults (PUC 12 months new and 6 on renewal, out of date since
16-11-2026; fitness 1 year on every renewal, out of date since 05-04-2022), the
tool names them in a banner at the top, with one button each to follow the rule.
The saved figures stay until you press it, and dates you have already saved never
change. A saved figure is used only where it gives no later a date than the rule:
the old 6-month PUC default would give a BS-III certificate 3 months too long, so
for such a vehicle, or one whose BS stage is not given, the rule decides and the
suggestion says your figure was not used.

## Scope and accuracy

**These figures are indicative, and the date on your paper always wins.**
Statutory validity periods vary by vehicle class, by the age of the vehicle, by
permit type and by state, and they change when the rules are amended. Treat
every suggested date as a prompt to check the certificate, never as a substitute
for reading it, and confirm the current requirement with your RTO or state
transport department before you act on it. The renewal checklists are the papers
a small fleet is usually asked for; the authority is the authority.

**There is no connection to any government system.** This tool does not talk to
VAHAN, Parivahan or SARATHI, and makes no outbound network calls at all. Nothing
you enter is verified against any official record. The dates in your vault are
whatever you typed from your own papers, so a date typed wrongly stays wrong
until you correct it. The official portal addresses are listed inside the tool
as plain text for you to copy into your own browser.

Last, this is a record-keeping tool, not legal advice. It tells you what your
own records say about a vehicle. It cannot tell you that your records are
complete.

## Development

```sh
gofmt -l .              # must print nothing
go vet ./...
go test ./... -count=1
go build -o /tmp/fleet-doc-expiry-vault-bin .
```

The rules live in `internal/fleet` as pure functions over plain values, with
table-driven tests covering every tier boundary, the leap-day arithmetic, the
month-end clamping and each blocking combination. The HTTP layer in `server.go`
holds no rules of its own.

MIT licensed.
