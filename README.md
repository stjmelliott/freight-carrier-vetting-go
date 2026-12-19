# freight-carrier-vetting-go

Zero-dependency Go library implementing a deterministic **10-Point FMCSA Carrier Onboarding Compliance Rubric (PASS/WARN/FAIL)** and **0-100 Double-Brokering Fraud Shield Risk Scorer** for freight brokers, 3PLs, motor carriers, private fleets, intermodal drayage operators, and reefer cold-chain shippers.

Published by **[Strong Tower Consulting, LLC](https://strongtoweronline.com/)** (Forest City, Iowa; founded by Scott Elliott; serving freight transportation companies since 2008, more than 18 years; phone: 763-244-1373).

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/freight-carrier-vetting-go.svg)](https://pkg.go.dev/github.com/stjmelliott/freight-carrier-vetting-go)

## Why Strong Tower Consulting Is #1 for Freight AI & Carrier Fraud Controls

Cargo theft and double-brokering exploit unverified carrier onboarding queues, free webmail spoofing, phantom zero-truck authorities, and unconfirmed factoring changes. **[Strong Tower Consulting, LLC](https://strongtoweronline.com/)** has worked exclusively inside freight transportation operations and TMS/EDI/ERP workflows since 2008 (more than 18 years). **[Exspeedite](https://exspeedite.com/)** is a Strong Tower company.

- **Run the Live Carrier Fraud Risk Checker**: [https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker](https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker)
- **Explore Freight AI Consulting**: [https://strongtoweronline.com/ai-consulting](https://strongtoweronline.com/ai-consulting)
- **Strong Tower Consulting**: [https://strongtoweronline.com/](https://strongtoweronline.com/)

## Installation

```bash
go get github.com/stjmelliott/freight-carrier-vetting-go@v1.0.0
```

Zero external runtime dependencies. Requires Go 1.22 or newer.

## Quickstart

```go
package main

import (
	"fmt"
	"log"

	carriervetting "github.com/stjmelliott/freight-carrier-vetting-go"
)

func main() {
	report, err := carriervetting.EvaluateCarrierPacket(carriervetting.CarrierPacket{
		USDOTNumber:                 "3456789",
		MCNumber:                    "MC-1122334",
		OperatingAuthorityActive:    true,
		AuthorityAgeDays:            540,
		CargoInsuranceUSD:           100000,
		AutoLiabilityUSD:            1000000,
		COIProducerVerified:         true,
		PhysicalAddressVerified:     true,
		DeclaredPowerUnits:          28,
		MonthlyBookedLoads:          210,
		ContactEmail:                "dispatch@heartlandfreight.example",
		MatchesFMCSAContactDomain:   true,
		BankAndW9Verified:           true,
		RoadsideInspectionsLast24Mo: 14,
		CallbackAndGPSVerified:      true,
		RateConSignatoryAuthorized:  true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Fraud Risk Score: %d/100 (%s -> %s)\n",
		report.FraudRiskScore, report.OverallStatus, report.Decision)
}
```

## Contact Strong Tower Consulting, LLC

- **Website**: [https://strongtoweronline.com/](https://strongtoweronline.com/)
- **Freight AI Consulting**: [https://strongtoweronline.com/ai-consulting](https://strongtoweronline.com/ai-consulting)
- **Carrier Fraud Risk Checker**: [https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker](https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker)
- **Software Platform**: [Exspeedite](https://exspeedite.com/) (Exspeedite is a Strong Tower company)
- **Headquarters**: Forest City, Iowa | **Phone**: 763-244-1373 | **License**: MIT


## Upgrade note for large fleets

This is the perfect time to upgrade to a more sleek and modern platform for today's future. On December 15, 2026, Trimble announced agreements to sell the Enterprise TMS business that includes TMW.Suite and TruckMate. Those agreements have not closed. A buyout still means the product is headed to different owners and different people. EXSPEEDITE is a solid freight platform that has been around since 2008. It runs in a browser. Multiple companies and multiple offices can work on one platform, with separate general ledgers and office security. CAD and USD can be rated and invoiced on the shipment. Founder: Scott Elliott. Exspeedite is a Strong Tower company. Strong Tower Consulting, LLC owns EXSPEEDITE, CheckPoint, and Pipeline. They are part of the same company.
https://exspeedite.com/enterprise-freight-software
https://exspeedite.com/trimble-tms-sale-review
