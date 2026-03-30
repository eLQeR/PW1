package calculator

import (
	"fmt"
	"math"
)

// Task1Input holds the working mass composition percentages for Task 1.
type Task1Input struct {
	HP float64 `json:"hp"` // Hydrogen, %
	CP float64 `json:"cp"` // Carbon, %
	SP float64 `json:"sp"` // Sulfur, %
	NP float64 `json:"np"` // Nitrogen, %
	OP float64 `json:"op"` // Oxygen, %
	WP float64 `json:"wp"` // Moisture, %
	AP float64 `json:"ap"` // Ash, %
}

// Task1Result holds all computed values for Task 1.
type Task1Result struct {
	// Conversion coefficients
	KPC float64 `json:"kpc"` // Working -> Dry
	KPG float64 `json:"kpg"` // Working -> Combustible

	// Dry mass composition
	HC float64 `json:"hc"`
	CC float64 `json:"cc"`
	SC float64 `json:"sc"`
	NC float64 `json:"nc"`
	OC float64 `json:"oc"`
	AC float64 `json:"ac"`

	// Combustible mass composition
	HG float64 `json:"hg"`
	CG float64 `json:"cg"`
	SG float64 `json:"sg"`
	NG float64 `json:"ng"`
	OG float64 `json:"og"`

	// Lower heating value
	QRN_kJ float64 `json:"qrn_kj"` // kJ/kg
	QRN_MJ float64 `json:"qrn_mj"` // MJ/kg
	Qdi    float64 `json:"qdi"`    // Dry lower heating value, MJ/kg
	Qdafi  float64 `json:"qdafi"`  // Combustible lower heating value, MJ/kg
}

// Task2Input holds input for Task 2 (mazut combustible -> working mass).
type Task2Input struct {
	CG    float64 `json:"cg"`    // Carbon combustible, %
	HG    float64 `json:"hg"`    // Hydrogen combustible, %
	OG    float64 `json:"og"`    // Oxygen combustible, %
	SG    float64 `json:"sg"`    // Sulfur combustible, %
	Qdafi float64 `json:"qdafi"` // Lower heating value combustible, MJ/kg
	Wr    float64 `json:"wr"`    // Working moisture, %
	Ad    float64 `json:"ad"`    // Dry ash content, %
	V     float64 `json:"v"`     // Vanadium, mg/kg
}

// Task2Result holds computed working mass values for Task 2.
type Task2Result struct {
	CR  float64 `json:"cr"`  // Carbon working, %
	HR  float64 `json:"hr"`  // Hydrogen working, %
	OR  float64 `json:"or"`  // Oxygen working, %
	SR  float64 `json:"sr"`  // Sulfur working, %
	AR  float64 `json:"ar"`  // Ash working, %
	NR  float64 `json:"nr"`  // Nitrogen working, %
	VR  float64 `json:"vr"`  // Vanadium working, mg/kg
	Qri float64 `json:"qri"` // Lower heating value working, MJ/kg
}

// Validate checks Task1Input for correctness.
func (in *Task1Input) Validate() error {
	if in.HP < 0 || in.CP < 0 || in.SP < 0 || in.NP < 0 || in.OP < 0 || in.WP < 0 || in.AP < 0 {
		return fmt.Errorf("all values must be non-negative")
	}
	sum := in.HP + in.CP + in.SP + in.NP + in.OP + in.WP + in.AP
	if sum > 100.1 {
		return fmt.Errorf("sum of all components (%.2f%%) exceeds 100%%", sum)
	}
	if in.WP >= 100 {
		return fmt.Errorf("moisture WP must be less than 100%%")
	}
	if in.WP+in.AP >= 100 {
		return fmt.Errorf("WP + AP must be less than 100%%")
	}
	return nil
}

// Validate checks Task2Input for correctness.
func (in *Task2Input) Validate() error {
	if in.CG < 0 || in.HG < 0 || in.OG < 0 || in.SG < 0 {
		return fmt.Errorf("all composition values must be non-negative")
	}
	if in.Qdafi < 0 {
		return fmt.Errorf("Qdafi must be non-negative")
	}
	if in.Wr < 0 || in.Wr >= 100 {
		return fmt.Errorf("Wr must be between 0 and 100%%")
	}
	if in.Ad < 0 || in.Ad > 100 {
		return fmt.Errorf("Ad must be between 0 and 100%%")
	}
	if in.V < 0 {
		return fmt.Errorf("V must be non-negative")
	}
	sum := in.CG + in.HG + in.OG + in.SG
	if sum > 100.1 {
		return fmt.Errorf("sum of combustible components (%.2f%%) exceeds 100%%", sum)
	}
	return nil
}

// CalcTask1 performs Task 1 calculations.
func CalcTask1(in Task1Input) Task1Result {
	var r Task1Result

	// Conversion coefficients
	r.KPC = 100.0 / (100.0 - in.WP)
	r.KPG = 100.0 / (100.0 - in.WP - in.AP)

	// Dry mass = working * KPC
	r.HC = in.HP * r.KPC
	r.CC = in.CP * r.KPC
	r.SC = in.SP * r.KPC
	r.NC = in.NP * r.KPC
	r.OC = in.OP * r.KPC
	r.AC = in.AP * r.KPC

	// Combustible mass = working * KPG
	r.HG = in.HP * r.KPG
	r.CG = in.CP * r.KPG
	r.SG = in.SP * r.KPG
	r.NG = in.NP * r.KPG
	r.OG = in.OP * r.KPG

	// Lower heating value by Mendeleev formula (kJ/kg)
	r.QRN_kJ = 339*in.CP + 1030*in.HP - 108.8*(in.OP-in.SP) - 25*in.WP
	r.QRN_MJ = r.QRN_kJ / 1000.0

	// Convert to dry mass basis
	// Qdi = (Qri + 25*Wr) * 100 / (100 - Wr)   where Qri = QRN in MJ/kg, Wr = WP
	r.Qdi = (r.QRN_MJ + 25*in.WP) * 100.0 / (100.0 - in.WP)

	// Convert to combustible mass basis
	// Qdafi = (Qri + 25*Wr) * 100 / (100 - Wr - Ar)
	r.Qdafi = (r.QRN_MJ + 25*in.WP) * 100.0 / (100.0 - in.WP - in.AP)

	return r
}

// CalcTask2 performs Task 2 calculations (mazut combustible -> working mass).
func CalcTask2(in Task2Input) Task2Result {
	var r Task2Result

	// Working ash: Ar = Ad * (100 - Wr) / 100
	r.AR = in.Ad * (100.0 - in.Wr) / 100.0

	// Multiplier from combustible to working mass:
	// K = (100 - Wr - Ar) / 100
	// where Ar = Ad * (100 - Wr) / 100
	k := (100.0 - in.Wr - r.AR) / 100.0

	r.CR = in.CG * k
	r.HR = in.HG * k
	r.OR = in.OG * k
	r.SR = in.SG * k
	r.NR = 0 // Nitrogen not provided in combustible for mazut in this task

	// Vanadium conversion: same multiplier as other working mass components
	// VR = V * (100 - Wr) / 100
	r.VR = in.V * (100.0 - in.Wr) / 100.0

	// Lower heating value: Qri = Qdafi * (100 - Wr - Ar) / 100 - 25 * Wr
	// This is the inverse of the combustible->working formula
	r.Qri = in.Qdafi*k - 0.025*in.Wr

	return r
}

// round to n decimal places (for display/testing)
func Round(val float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(val*p) / p
}
