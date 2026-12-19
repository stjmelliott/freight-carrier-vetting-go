package carriervetting

import "testing"

func cleanCarrierPacket() CarrierPacket {
	return CarrierPacket{
		USDOTNumber:                 "3456789",
		MCNumber:                    "MC-1122334",
		OperatingAuthorityActive:    true,
		AuthorityAgeDays:            540,
		CargoInsuranceUSD:           100000,
		AutoLiabilityUSD:            1000000,
		COIProducerVerified:         true,
		PhysicalAddressVerified:     true,
		VirtualMailboxDetected:      false,
		DeclaredPowerUnits:          28,
		MonthlyBookedLoads:          210,
		ContactEmail:                "dispatch@heartlandfreight.example",
		MatchesFMCSAContactDomain:   true,
		BankAndW9Verified:           true,
		UnverifiedFactoringChange:   false,
		SafetyRatingUnsatisfactory:  false,
		ActiveOutOfServiceOrder:     false,
		RoadsideInspectionsLast24Mo: 14,
		CallbackAndGPSVerified:      true,
		DuplicatePhoneOrMCFlagged:   false,
		RateConSignatoryAuthorized:  true,
	}
}

func TestCleanCarrierApprovesZeroRisk(t *testing.T) {
	rep, err := EvaluateCarrierPacket(cleanCarrierPacket())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.FraudRiskScore != 0 {
		t.Fatalf("expected 0 fraud risk score, got %d", rep.FraudRiskScore)
	}
	if rep.OverallStatus != StatusPass || rep.Decision != DecisionApprove {
		t.Fatalf("expected PASS/APPROVE, got %s/%s", rep.OverallStatus, rep.Decision)
	}
	if rep.PassCount != 10 || rep.WarnCount != 0 || rep.FailCount != 0 {
		t.Fatalf("expected 10/0/0 counts, got %d/%d/%d", rep.PassCount, rep.WarnCount, rep.FailCount)
	}
}

func TestDoubleBrokerFraudPacketBlocksFailClosed(t *testing.T) {
	p := cleanCarrierPacket()
	p.OperatingAuthorityActive = false
	p.VirtualMailboxDetected = true
	p.DeclaredPowerUnits = 0
	p.MonthlyBookedLoads = 45
	p.ContactEmail = "fastfreight99@gmail.com"
	p.MatchesFMCSAContactDomain = false
	p.UnverifiedFactoringChange = true
	p.DuplicatePhoneOrMCFlagged = true

	rep, err := EvaluateCarrierPacket(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Decision != DecisionBlockHold || rep.OverallStatus != StatusFail {
		t.Fatalf("expected FAIL/BLOCK_HOLD, got %s/%s", rep.OverallStatus, rep.Decision)
	}
	if rep.FraudRiskScore < 50 {
		t.Fatalf("expected elevated fraud risk score >= 50, got %d", rep.FraudRiskScore)
	}
	if len(rep.HardBlocks) < 3 {
		t.Fatalf("expected multiple hard blocks, got %d", len(rep.HardBlocks))
	}
}

func TestNewEntrantTriggersManualComplianceReview(t *testing.T) {
	p := cleanCarrierPacket()
	p.AuthorityAgeDays = 45
	p.CallbackAndGPSVerified = false

	rep, err := EvaluateCarrierPacket(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.OverallStatus != StatusWarn || rep.Decision != DecisionManualComplianceReview {
		t.Fatalf("expected WARN/MANUAL_COMPLIANCE_REVIEW, got %s/%s", rep.OverallStatus, rep.Decision)
	}
	if rep.WarnCount != 2 {
		t.Fatalf("expected 2 warnings, got %d", rep.WarnCount)
	}
}

func TestValidationRejectsMissingUSDOT(t *testing.T) {
	p := cleanCarrierPacket()
	p.USDOTNumber = "   "
	if _, err := EvaluateCarrierPacket(p); err == nil {
		t.Fatal("expected error for blank USDOT number")
	}
}
