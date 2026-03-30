package calculator

import (
	"math"
	"testing"
)

const tolerance = 0.06 // allow rounding differences (control example uses rounded intermediates)

func approxEq(a, b, tol float64) bool {
	return math.Abs(a-b) < tol
}

func assertApprox(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if !approxEq(got, want, tol) {
		t.Errorf("%s: got %.4f, want %.4f (tol %.4f)", name, got, want, tol)
	}
}

// ------------------------------------------------------------------
// Task 1: Control example
// ------------------------------------------------------------------

func TestCalcTask1_ControlExample(t *testing.T) {
	in := Task1Input{
		HP: 1.9, CP: 21.1, SP: 2.60, NP: 0.20, OP: 7.10, WP: 53.0, AP: 14.1,
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	r := CalcTask1(in)

	assertApprox(t, "KPC", r.KPC, 2.13, tolerance)
	assertApprox(t, "KPG", r.KPG, 3.04, tolerance)

	// Dry mass
	assertApprox(t, "HC", r.HC, 4.04, tolerance)
	assertApprox(t, "CC", r.CC, 44.94, tolerance)
	assertApprox(t, "SC", r.SC, 5.54, tolerance)
	assertApprox(t, "NC", r.NC, 0.426, tolerance)
	assertApprox(t, "OC", r.OC, 15.12, tolerance)
	assertApprox(t, "AC", r.AC, 30.0, 0.1)

	// Combustible mass
	assertApprox(t, "HG", r.HG, 5.78, tolerance)
	assertApprox(t, "CG", r.CG, 64.14, tolerance)
	assertApprox(t, "SG", r.SG, 7.90, tolerance)
	assertApprox(t, "NG", r.NG, 0.608, tolerance)
	assertApprox(t, "OG", r.OG, 21.58, tolerance)

	// Lower heating value
	assertApprox(t, "QRN_kJ", r.QRN_kJ, 7295.3, 1.0)
	assertApprox(t, "QRN_MJ", r.QRN_MJ, 7.2953, 0.01)
}

// ------------------------------------------------------------------
// Task 1: Variant 2
// ------------------------------------------------------------------

func TestCalcTask1_Variant2(t *testing.T) {
	in := Task1Input{
		HP: 4.2, CP: 62.1, SP: 3.30, NP: 1.20, OP: 6.40, WP: 7.0, AP: 15.8,
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	r := CalcTask1(in)

	// Verify coefficients
	expectedKPC := 100.0 / (100.0 - 7.0)
	expectedKPG := 100.0 / (100.0 - 7.0 - 15.8)
	assertApprox(t, "KPC", r.KPC, expectedKPC, 0.001)
	assertApprox(t, "KPG", r.KPG, expectedKPG, 0.001)

	// Verify sum of dry mass ≈ 100%
	drySum := r.HC + r.CC + r.SC + r.NC + r.OC + r.AC
	assertApprox(t, "DrySum", drySum, 100.0, 0.5)

	// Verify sum of combustible mass ≈ 100%
	combSum := r.HG + r.CG + r.SG + r.NG + r.OG
	assertApprox(t, "CombustibleSum", combSum, 100.0, 0.5)

	// QRN should be positive for this fuel
	if r.QRN_kJ <= 0 {
		t.Errorf("QRN_kJ should be positive, got %.2f", r.QRN_kJ)
	}
}

// ------------------------------------------------------------------
// Task 2: Control example (mazut)
// ------------------------------------------------------------------

func TestCalcTask2_ControlExample(t *testing.T) {
	in := Task2Input{
		CG: 85.50, HG: 11.20, OG: 0.80, SG: 2.50,
		Qdafi: 40.40, Wr: 2.00, Ad: 0.15, V: 333.3,
	}
	if err := in.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	r := CalcTask2(in)

	assertApprox(t, "CR", r.CR, 83.66, tolerance)
	assertApprox(t, "HR", r.HR, 10.96, tolerance)
	assertApprox(t, "OR", r.OR, 0.78, tolerance)
	assertApprox(t, "SR", r.SR, 2.45, tolerance)
	assertApprox(t, "AR", r.AR, 0.15, tolerance)
	assertApprox(t, "VR", r.VR, 326.63, 0.1)
	assertApprox(t, "Qri", r.Qri, 39.48, 0.02)
}

// ------------------------------------------------------------------
// Validation tests
// ------------------------------------------------------------------

func TestTask1Input_Validate_Negative(t *testing.T) {
	in := Task1Input{HP: -1, CP: 21.1, SP: 2.60, NP: 0.20, OP: 7.10, WP: 53.0, AP: 14.1}
	if err := in.Validate(); err == nil {
		t.Error("expected error for negative HP")
	}
}

func TestTask1Input_Validate_SumOver100(t *testing.T) {
	in := Task1Input{HP: 50, CP: 50, SP: 0, NP: 0, OP: 0, WP: 0, AP: 0}
	if err := in.Validate(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	in2 := Task1Input{HP: 50, CP: 50, SP: 5, NP: 0, OP: 0, WP: 0, AP: 0}
	if err := in2.Validate(); err == nil {
		t.Error("expected error for sum > 100")
	}
}

func TestTask1Input_Validate_WP100(t *testing.T) {
	in := Task1Input{HP: 0, CP: 0, SP: 0, NP: 0, OP: 0, WP: 100, AP: 0}
	if err := in.Validate(); err == nil {
		t.Error("expected error for WP=100")
	}
}

func TestTask1Input_Validate_WP_AP_Sum100(t *testing.T) {
	in := Task1Input{HP: 0, CP: 0, SP: 0, NP: 0, OP: 0, WP: 50, AP: 50}
	if err := in.Validate(); err == nil {
		t.Error("expected error for WP+AP=100")
	}
}

func TestTask2Input_Validate_Negative(t *testing.T) {
	in := Task2Input{CG: -1, HG: 11.20, OG: 0.80, SG: 2.50, Qdafi: 40.40, Wr: 2.0, Ad: 0.15, V: 333.3}
	if err := in.Validate(); err == nil {
		t.Error("expected error for negative CG")
	}
}

func TestTask2Input_Validate_WrRange(t *testing.T) {
	in := Task2Input{CG: 85, HG: 11, OG: 1, SG: 2, Qdafi: 40, Wr: 100, Ad: 0.1, V: 100}
	if err := in.Validate(); err == nil {
		t.Error("expected error for Wr=100")
	}
}

// ------------------------------------------------------------------
// Edge cases
// ------------------------------------------------------------------

func TestCalcTask1_ZeroMoisture(t *testing.T) {
	in := Task1Input{HP: 5, CP: 70, SP: 3, NP: 1, OP: 6, WP: 0, AP: 15}
	if err := in.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := CalcTask1(in)
	assertApprox(t, "KPC", r.KPC, 1.0, 0.001)

	// Dry mass should equal working mass when WP=0
	assertApprox(t, "HC==HP", r.HC, in.HP, 0.001)
}

func TestCalcTask2_ZeroAsh(t *testing.T) {
	in := Task2Input{CG: 85, HG: 11, OG: 1, SG: 3, Qdafi: 40, Wr: 5, Ad: 0, V: 100}
	if err := in.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := CalcTask2(in)
	assertApprox(t, "AR", r.AR, 0, 0.001)

	// k = (100 - 5 - 0) / 100 = 0.95
	assertApprox(t, "CR", r.CR, 85*0.95, 0.01)
}

func TestRound(t *testing.T) {
	if Round(2.12766, 2) != 2.13 {
		t.Errorf("Round(2.12766, 2) = %f, want 2.13", Round(2.12766, 2))
	}
	if Round(3.03951, 2) != 3.04 {
		t.Errorf("Round(3.03951, 2) = %f, want 3.04", Round(3.03951, 2))
	}
}
