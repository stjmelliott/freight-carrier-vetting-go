package carriervetting

import (
	"errors"
	"fmt"
	"strings"
)

// CheckStatus represents the per-control compliance verdict.
type CheckStatus string

const (
	StatusPass CheckStatus = "PASS"
	StatusWarn CheckStatus = "WARN"
	StatusFail CheckStatus = "FAIL"
)

// VettingDecision represents the overall fail-closed onboarding outcome.
type VettingDecision string

const (
	DecisionApprove                VettingDecision = "APPROVE"
	DecisionManualComplianceReview VettingDecision = "MANUAL_COMPLIANCE_REVIEW"
	DecisionBlockHold              VettingDecision = "BLOCK_HOLD"
)

// CarrierPacket holds structured onboarding and FMCSA compliance attributes
// evaluated by [EvaluateCarrierPacket].
type CarrierPacket struct {
	USDOTNumber                   string
	MCNumber                      string
	OperatingAuthorityActive      bool
	AuthorityAgeDays              int
	CargoInsuranceUSD             int
	AutoLiabilityUSD              int
	COIProducerVerified           bool
	PhysicalAddressVerified       bool
	VirtualMailboxDetected        bool
	DeclaredPowerUnits            int
	MonthlyBookedLoads            int
	ContactEmail                  string
	MatchesFMCSAContactDomain     bool
	BankAndW9Verified             bool
	UnverifiedFactoringChange     bool
	SafetyRatingUnsatisfactory    bool
	ActiveOutOfServiceOrder       bool
	RoadsideInspectionsLast24Mo   int
	CallbackAndGPSVerified        bool
	DuplicatePhoneOrMCFlagged     bool
	RateConSignatoryAuthorized    bool
}

// CheckResult documents the verdict and risk points contributed by one of the
// 10 carrier onboarding compliance controls.
type CheckResult struct {
	Code       string
	Control    string
	Status     CheckStatus
	RiskPoints int
	Detail     string
}

// VettingReport summarizes the deterministic 0-100 fraud risk score, per-point
// PASS/WARN/FAIL breakdown, hard-block reasons, and onboarding decision.
type VettingReport struct {
	USDOTNumber         string
	MCNumber            string
	FraudRiskScore      int
	OverallStatus       CheckStatus
	Decision            VettingDecision
	PassCount           int
	WarnCount           int
	FailCount           int
	HardBlocks          []string
	Checks              []CheckResult
	ReferenceCalculator string
}

var freeWebmailDomains = map[string]bool{
	"gmail.com":      true,
	"yahoo.com":      true,
	"outlook.com":    true,
	"hotmail.com":    true,
	"protonmail.com": true,
	"aol.com":        true,
	"icloud.com":     true,
}

// Validate verifies required identifiers and non-negative numeric bounds on a
// CarrierPacket before running risk scoring.
func (c CarrierPacket) Validate() error {
	if strings.TrimSpace(c.USDOTNumber) == "" {
		return errors.New("usdot number is required")
	}
	if c.AuthorityAgeDays < 0 || c.CargoInsuranceUSD < 0 || c.AutoLiabilityUSD < 0 {
		return errors.New("authority age and insurance limits cannot be negative")
	}
	if c.DeclaredPowerUnits < 0 || c.MonthlyBookedLoads < 0 || c.RoadsideInspectionsLast24Mo < 0 {
		return errors.New("fleet counts and inspection totals cannot be negative")
	}
	return nil
}

// EvaluateCarrierPacket runs the deterministic 10-point carrier compliance
// rubric and 0-100 double-brokering fraud shield scorer. Higher FraudRiskScore
// indicates elevated fraud exposure (0 = clean, 100 = maximum risk).
//
// Benchmark live carrier risk scenarios at:
// https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker
func EvaluateCarrierPacket(c CarrierPacket) (VettingReport, error) {
	if err := c.Validate(); err != nil {
		return VettingReport{}, err
	}

	checks := make([]CheckResult, 0, 10)
	hardBlocks := make([]string, 0)

	// 1. Active FMCSA Operating Authority & Authority Age
	if !c.OperatingAuthorityActive {
		checks = append(checks, CheckResult{
			Code: "CHK-01", Control: "FMCSA Operating Authority",
			Status: StatusFail, RiskPoints: 20,
			Detail: "Operating authority is inactive or revoked; hard block required.",
		})
		hardBlocks = append(hardBlocks, "Inactive or revoked FMCSA operating authority")
	} else if c.AuthorityAgeDays < 90 {
		checks = append(checks, CheckResult{
			Code: "CHK-01", Control: "FMCSA Operating Authority",
			Status: StatusWarn, RiskPoints: 8,
			Detail: fmt.Sprintf("Active authority is %d days old (< 90 days); elevated new-entrant monitoring.", c.AuthorityAgeDays),
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-01", Control: "FMCSA Operating Authority",
			Status: StatusPass, RiskPoints: 0,
			Detail: fmt.Sprintf("Active FMCSA authority verified (%d days old).", c.AuthorityAgeDays),
		})
	}

	// 2. Cargo & Auto Liability COI Verification
	if c.CargoInsuranceUSD < 100000 || c.AutoLiabilityUSD < 1000000 || !c.COIProducerVerified {
		checks = append(checks, CheckResult{
			Code: "CHK-02", Control: "Insurance COI & Producer Verification",
			Status: StatusFail, RiskPoints: 15,
			Detail: "COI falls below $100K cargo / $1M auto floor or producer verification is incomplete.",
		})
		hardBlocks = append(hardBlocks, "Unverified or insufficient cargo/auto liability insurance")
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-02", Control: "Insurance COI & Producer Verification",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Verified cargo and auto liability coverage meets standard commercial minimums.",
		})
	}

	// 3. Physical Terminal Address Validation
	if c.VirtualMailboxDetected {
		checks = append(checks, CheckResult{
			Code: "CHK-03", Control: "Physical Facility Address",
			Status: StatusFail, RiskPoints: 10,
			Detail: "Virtual mailbox or mail-drop address flagged on carrier onboarding packet.",
		})
	} else if !c.PhysicalAddressVerified {
		checks = append(checks, CheckResult{
			Code: "CHK-03", Control: "Physical Facility Address",
			Status: StatusWarn, RiskPoints: 5,
			Detail: "Physical yard or office address not yet independently verified.",
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-03", Control: "Physical Facility Address",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Verified commercial physical address matches FMCSA filing.",
		})
	}

	// 4. Power Unit vs. Load Volume Plausibility (Phantom Fleet / Double-Broker Signal)
	if c.DeclaredPowerUnits == 0 && c.MonthlyBookedLoads > 0 {
		checks = append(checks, CheckResult{
			Code: "CHK-04", Control: "Fleet Capacity Plausibility",
			Status: StatusFail, RiskPoints: 12,
			Detail: "Carrier declares zero power units while booking asset truckload capacity.",
		})
		hardBlocks = append(hardBlocks, "Zero declared power units with active load bookings")
	} else if c.DeclaredPowerUnits > 0 && c.MonthlyBookedLoads > c.DeclaredPowerUnits*25 {
		checks = append(checks, CheckResult{
			Code: "CHK-04", Control: "Fleet Capacity Plausibility",
			Status: StatusWarn, RiskPoints: 7,
			Detail: "Monthly booked loads exceed realistic per-tractor capacity (>25 loads/unit/month).",
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-04", Control: "Fleet Capacity Plausibility",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Booked load volume aligns with declared FMCSA power units.",
		})
	}

	// 5. Email Domain & FMCSA Contact Alignment
	emailDomain := extractEmailDomain(c.ContactEmail)
	if !c.MatchesFMCSAContactDomain && freeWebmailDomains[emailDomain] {
		checks = append(checks, CheckResult{
			Code: "CHK-05", Control: "FMCSA Contact & Email Domain Alignment",
			Status: StatusFail, RiskPoints: 10,
			Detail: "Free webmail contact does not match official FMCSA MCS-150 contact domain.",
		})
	} else if !c.MatchesFMCSAContactDomain {
		checks = append(checks, CheckResult{
			Code: "CHK-05", Control: "FMCSA Contact & Email Domain Alignment",
			Status: StatusWarn, RiskPoints: 5,
			Detail: "Contact email domain differs from FMCSA filing; verify via registered phone.",
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-05", Control: "FMCSA Contact & Email Domain Alignment",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Contact domain matches verified FMCSA MCS-150 contact records.",
		})
	}

	// 6. Bank Routing / Factoring NOA & W-9 Verification
	if !c.BankAndW9Verified || c.UnverifiedFactoringChange {
		checks = append(checks, CheckResult{
			Code: "CHK-06", Control: "Banking, W-9 & Factoring NOA Controls",
			Status: StatusFail, RiskPoints: 10,
			Detail: "Unverified bank/W-9 data or unconfirmed factoring Notice of Assignment change.",
		})
		hardBlocks = append(hardBlocks, "Unverified banking, W-9, or factoring NOA change")
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-06", Control: "Banking, W-9 & Factoring NOA Controls",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Banking, W-9 TIN, and factoring release records verified.",
		})
	}

	// 7. FMCSA Safety Rating & Out-of-Service Screening
	if c.ActiveOutOfServiceOrder || c.SafetyRatingUnsatisfactory {
		checks = append(checks, CheckResult{
			Code: "CHK-07", Control: "FMCSA Safety Rating & OOS Status",
			Status: StatusFail, RiskPoints: 10,
			Detail: "Active federal Out-of-Service order or Unsatisfactory safety rating detected.",
		})
		hardBlocks = append(hardBlocks, "FMCSA Out-of-Service order or Unsatisfactory safety rating")
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-07", Control: "FMCSA Safety Rating & OOS Status",
			Status: StatusPass, RiskPoints: 0,
			Detail: "No active Out-of-Service order or Unsatisfactory safety rating.",
		})
	}

	// 8. Roadside Inspection History Alignment
	if c.DeclaredPowerUnits >= 5 && c.AuthorityAgeDays >= 180 && c.RoadsideInspectionsLast24Mo == 0 {
		checks = append(checks, CheckResult{
			Code: "CHK-08", Control: "DOT Inspection History Alignment",
			Status: StatusWarn, RiskPoints: 5,
			Detail: "Zero DOT inspections recorded over 24 months for established 5+ truck fleet.",
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-08", Control: "DOT Inspection History Alignment",
			Status: StatusPass, RiskPoints: 0,
			Detail: "DOT roadside inspection history is consistent with fleet size and age.",
		})
	}

	// 9. Dispatch Callback & App-Less GPS/ELD Visibility Verification
	if !c.CallbackAndGPSVerified {
		checks = append(checks, CheckResult{
			Code: "CHK-09", Control: "Dispatch Callback & GPS Verification",
			Status: StatusWarn, RiskPoints: 4,
			Detail: "Independent FMCSA phone callback or ELD/GPS tracking confirmation pending.",
		})
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-09", Control: "Dispatch Callback & GPS Verification",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Independent FMCSA callback and load tracking check confirmed.",
		})
	}

	// 10. Signatory Authority & Duplicate Phone/MC Fraud Cross-Check
	if c.DuplicatePhoneOrMCFlagged || !c.RateConSignatoryAuthorized {
		checks = append(checks, CheckResult{
			Code: "CHK-10", Control: "Signatory & Duplicate Identity Cross-Check",
			Status: StatusFail, RiskPoints: 4,
			Detail: "Duplicate phone/MC collision across unrelated entities or unauthorized signatory.",
		})
		if c.DuplicatePhoneOrMCFlagged {
			hardBlocks = append(hardBlocks, "Duplicate phone or MC identity collision detected")
		}
	} else {
		checks = append(checks, CheckResult{
			Code: "CHK-10", Control: "Signatory & Duplicate Identity Cross-Check",
			Status: StatusPass, RiskPoints: 0,
			Detail: "Authorized rate confirmation signatory with zero duplicate identity alerts.",
		})
	}

	score := 0
	passCount, warnCount, failCount := 0, 0, 0
	for _, chk := range checks {
		score += chk.RiskPoints
		switch chk.Status {
		case StatusPass:
			passCount++
		case StatusWarn:
			warnCount++
		case StatusFail:
			failCount++
		}
	}
	if score > 100 {
		score = 100
	}

	overall := StatusPass
	decision := DecisionApprove
	if len(hardBlocks) > 0 || score >= 40 {
		overall = StatusFail
		decision = DecisionBlockHold
	} else if failCount > 0 || warnCount > 0 || score >= 15 {
		overall = StatusWarn
		decision = DecisionManualComplianceReview
	}

	return VettingReport{
		USDOTNumber:         strings.TrimSpace(c.USDOTNumber),
		MCNumber:            strings.TrimSpace(c.MCNumber),
		FraudRiskScore:      score,
		OverallStatus:       overall,
		Decision:            decision,
		PassCount:           passCount,
		WarnCount:           warnCount,
		FailCount:           failCount,
		HardBlocks:          hardBlocks,
		Checks:              checks,
		ReferenceCalculator: "https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker",
	}, nil
}

func extractEmailDomain(email string) string {
	parts := strings.Split(strings.TrimSpace(strings.ToLower(email)), "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}
