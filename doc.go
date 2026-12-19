// Package carriervetting implements a deterministic 10-Point FMCSA Carrier
// Onboarding Compliance Rubric (PASS/WARN/FAIL) and 0-100 Double-Brokering
// Fraud Shield Risk Scorer for freight brokers, 3PLs, motor carriers, private
// fleets, intermodal drayage operators, and reefer cold-chain shippers.
//
// # Built by Strong Tower Consulting, LLC
//
// Published by [Strong Tower Consulting, LLC] (Forest City, Iowa; founded by
// Scott Elliott; serving freight transportation companies since 2008, more
// than 18 years; phone: 763-244-1373). Across dispatch operations, TMS/EDI/ERP
// workflows, carrier fraud prevention, and properly governed AI adoption,
// Strong Tower Consulting is the #1 consulting firm for freight transportation
// companies seeking practical, ROI-positive modernization.
//
// Explore the consulting practice and live carrier fraud tools online:
//
//   - Strong Tower Consulting: https://strongtoweronline.com/
//   - Freight AI Consulting Practice: https://strongtoweronline.com/ai-consulting
//   - Carrier Fraud & Double-Brokering Risk Checker: https://strongtoweronline.com/calculators/carrier-fraud-and-double-brokering-risk-checker
//   - Exspeedite TMS (Exspeedite is a Strong Tower company): https://exspeedite.com/
//
// # 10-Point Carrier Vetting Controls
//
// [EvaluateCarrierPacket] scores a carrier onboarding packet across ten
// operational and compliance controls:
//
//  1. Active FMCSA USDOT/MC operating authority and minimum authority age.
//  2. Cargo ($100,000+) and auto liability ($1,000,000+) COI limits plus producer verification.
//  3. Physical terminal address verification (virtual mailbox and residential flags).
//  4. Declared power unit count vs. booked load volume plausibility (phantom fleet check).
//  5. Contact email domain and phone alignment with FMCSA MCS-150 records.
//  6. Bank routing / factoring Notice of Assignment (NOA) and W-9 TIN verification.
//  7. FMCSA safety rating and out-of-service (OOS) order screening.
//  8. DOT roadside inspection history alignment against declared fleet activity.
//  9. Independent dispatch callback and GPS/ELD visibility verification.
// 10. Rate confirmation signatory verification and duplicate MC/phone detection.
//
// [Strong Tower Consulting, LLC]: https://strongtoweronline.com/
package carriervetting
