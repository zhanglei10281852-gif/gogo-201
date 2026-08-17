package formula

import (
	"math"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestParseCountsAndMasses(t *testing.T) {
	cases := []struct {
		text  string
		flat  string
		mass  float64
		atoms int
		kinds int
	}{
		{"H2O", "H2O", 18.015, 3, 2},
		{"O2", "O2", 31.998, 2, 1},
		{"Fe", "Fe", 55.845, 1, 1},
		{"Fe2O3", "Fe2O3", 159.687, 5, 2},
		{"Fe2(SO4)3", "Fe2S3O12", 399.858, 17, 3},
		{"Ca(OH)2", "CaO2H2", 74.092, 5, 3},
		{"CuSO4", "CuSO4", 159.602, 6, 3},
		{"CO2", "CO2", 44.009, 3, 2},
	}
	for _, one := range cases {
		held, err := Parse(one.text)
		if err != nil {
			t.Errorf("Parse(%s): %v", one.text, err)
			continue
		}
		if got := held.Canonical(); got != one.flat {
			t.Errorf("Parse(%s).Canonical() = %q, want %q", one.text, got, one.flat)
		}
		if got := held.Mass(); !near(got, one.mass) {
			t.Errorf("Parse(%s).Mass() = %v, want %v", one.text, got, one.mass)
		}
		if got := held.Atoms(); got != one.atoms {
			t.Errorf("Parse(%s).Atoms() = %d, want %d", one.text, got, one.atoms)
		}
		if got := held.Len(); got != one.kinds {
			t.Errorf("Parse(%s).Len() = %d, want %d", one.text, got, one.kinds)
		}
	}
}

func TestParseKeepsTheOrderItWasWrittenIn(t *testing.T) {
	held := MustParse("H2SO4")
	var symbols []string
	for _, one := range held.Elements() {
		symbols = append(symbols, one.Symbol)
	}
	if strings.Join(symbols, ",") != "H,S,O" {
		t.Fatalf("Elements() = %v, want the order H,S,O it was written in", symbols)
	}
	var sorted []string
	for _, one := range held.Sorted() {
		sorted = append(sorted, one.Symbol)
	}
	if strings.Join(sorted, ",") != "H,O,S" {
		t.Fatalf("Sorted() = %v, want H,O,S", sorted)
	}
	if held.Canonical() != "H2SO4" {
		t.Fatalf("Canonical() = %q, want H2SO4", held.Canonical())
	}
}

func TestElementsIsTheCallersOwnCopy(t *testing.T) {
	held := MustParse("Fe2O3")
	scaled := held.Elements()
	for at := range scaled {
		scaled[at].N *= 7
	}
	if got := held.Count("Fe"); got != 2 {
		t.Fatalf("after multiplying up a copy of Elements(), Count(Fe) = %d, want 2", got)
	}
	if got := held.Canonical(); got != "Fe2O3" {
		t.Fatalf("after multiplying up a copy of Elements(), Canonical() = %q, want Fe2O3", got)
	}
	if got := held.Mass(); !near(got, 159.687) {
		t.Fatalf("after multiplying up a copy of Elements(), Mass() = %v, want 159.687", got)
	}
	if got := held.Atoms(); got != 5 {
		t.Fatalf("after multiplying up a copy of Elements(), Atoms() = %d, want 5", got)
	}
	sorted := held.Sorted()
	for at := range sorted {
		sorted[at].N = 0
	}
	if held.Atoms() != 5 {
		t.Fatalf("Sorted() handed out the formula's own counts")
	}
}

func TestWaterOfCrystallisation(t *testing.T) {
	for _, text := range []string{"CuSO4·5H2O", "CuSO4*5H2O", "CuSO4.5H2O", "CuSO4•5H2O"} {
		held, err := Parse(text)
		if err != nil {
			t.Errorf("Parse(%s): %v", text, err)
			continue
		}
		if got := held.Canonical(); got != "CuSO9H10" {
			t.Errorf("Parse(%s).Canonical() = %q, want CuSO9H10", text, got)
		}
		if got := held.Count("O"); got != 9 {
			t.Errorf("Parse(%s).Count(O) = %d, want 9: the five multiplies the whole water", text, got)
		}
		if got := held.Count("H"); got != 10 {
			t.Errorf("Parse(%s).Count(H) = %d, want 10", text, got)
		}
		if got := held.Mass(); !near(got, 249.677) {
			t.Errorf("Parse(%s).Mass() = %v, want 249.677", text, got)
		}
		if got := held.Atoms(); got != 21 {
			t.Errorf("Parse(%s).Atoms() = %d, want 21", text, got)
		}
	}
}

func TestCharge(t *testing.T) {
	cases := []struct {
		text   string
		charge int
		flat   string
	}{
		{"SO4^2-", -2, "SO4^2-"},
		{"H^+", 1, "H^+"},
		{"Fe^2+", 2, "Fe^2+"},
		{"Fe^3+", 3, "Fe^3+"},
		{"MnO4^-", -1, "MnO4^-"},
		{"H2O", 0, "H2O"},
	}
	for _, one := range cases {
		held, err := Parse(one.text)
		if err != nil {
			t.Errorf("Parse(%s): %v", one.text, err)
			continue
		}
		if got := held.Charge(); got != one.charge {
			t.Errorf("Parse(%s).Charge() = %d, want %d", one.text, got, one.charge)
		}
		if got := held.Ionic(); got != (one.charge != 0) {
			t.Errorf("Parse(%s).Ionic() = %v", one.text, got)
		}
		if got := held.Canonical(); got != one.flat {
			t.Errorf("Parse(%s).Canonical() = %q, want %q", one.text, got, one.flat)
		}
	}
	if held := MustParse("SO4^2-"); !near(held.Mass(), 96.056) {
		t.Errorf("SO4^2- weighs %v, want 96.056", held.Mass())
	}
}

func TestSymbolsAreReadLongestFirst(t *testing.T) {
	cobalt := MustParse("Co")
	if cobalt.Len() != 1 || cobalt.Count("Co") != 1 {
		t.Fatalf("Co reads as %v, want one cobalt", cobalt.Elements())
	}
	monoxide := MustParse("CO")
	if monoxide.Len() != 2 || monoxide.Count("C") != 1 || monoxide.Count("O") != 1 {
		t.Fatalf("CO reads as %v, want a carbon and an oxygen", monoxide.Elements())
	}
	if !near(cobalt.Mass(), 58.933) || !near(monoxide.Mass(), 28.01) {
		t.Fatalf("Co weighs %v and CO weighs %v", cobalt.Mass(), monoxide.Mass())
	}
	if MustParse("Cl2").Count("Cl") != 2 {
		t.Fatalf("Cl2 is two chlorines and not a carbon")
	}
}

func TestComposition(t *testing.T) {
	shares := MustParse("H2O").Composition()
	if len(shares) != 2 {
		t.Fatalf("Composition() of water has %d entries, want 2", len(shares))
	}
	if shares[0].Symbol != "H" || shares[0].N != 2 || !near(shares[0].Mass, 2.016) {
		t.Errorf("Composition()[0] = %+v", shares[0])
	}
	if !near(shares[0].Percent, 11.19067443796836) {
		t.Errorf("hydrogen is %v per cent of water, want 11.19067443796836", shares[0].Percent)
	}
	total := 0.0
	for _, one := range shares {
		total += one.Percent
	}
	if !near(total, 100) {
		t.Errorf("the shares add to %v per cent, want 100", total)
	}
}

func TestSame(t *testing.T) {
	if !Same(MustParse("H2O"), MustParse("H2O")) {
		t.Errorf("H2O is not the same as H2O")
	}
	if Same(MustParse("H2O"), MustParse("OH2")) {
		t.Errorf("H2O and OH2 are the same substance written two ways and not the same writing")
	}
	if Same(MustParse("Fe"), MustParse("Fe^2+")) {
		t.Errorf("Fe and Fe^2+ differ in their charge")
	}
	if Same(nil, MustParse("H2O")) {
		t.Errorf("nil is not a formula")
	}
	if !Same(nil, nil) {
		t.Errorf("Same(nil, nil) should hold")
	}
}

func TestParseRefuses(t *testing.T) {
	cases := []struct {
		text string
		says string
	}{
		{"", "there is no formula to read"},
		{"   ", "there is no formula to read"},
		{"Xx2O", "not an element"},
		{"fe2O3", "where an element or a bracket should be"},
		{"Fe2(SO4]3", "closes it with"},
		{"Ca(OH2", "never closes it"},
		{"Fe()", "empty group"},
		{"H0O", "count of 0"},
		{"H2000", "past the 1000"},
		{"SO4^", "no charge after it"},
		{"^2-", "no formula in front of it"},
		{"SO4^2", "wants a plus or a minus"},
		{"SO4^99-", "this tool reads 1 to 12"},
		{"CuSO4·5", "nothing after one of its dots"},
		{"H2/O", "where an element or a bracket should be"},
	}
	for _, one := range cases {
		held, err := Parse(one.text)
		if err == nil {
			t.Errorf("Parse(%q) came back with %s and no error", one.text, held.Canonical())
			continue
		}
		if !strings.Contains(err.Error(), one.says) {
			t.Errorf("Parse(%q) says %q, want it to mention %q", one.text, err, one.says)
		}
	}
}

func TestCountStringAndRender(t *testing.T) {
	if got := (Count{Symbol: "O", N: 1}).String(); got != "O" {
		t.Errorf("one oxygen prints as %q, want O", got)
	}
	if got := (Count{Symbol: "O", N: 3}).String(); got != "O3" {
		t.Errorf("three oxygens print as %q, want O3", got)
	}
	text := MustParse("Fe2(SO4)3").Render()
	for _, want := range []string{"Fe2(SO4)3", "Fe2S3O12", "399.8580", "17 atom(s)"} {
		if !strings.Contains(text, want) {
			t.Errorf("Render() leaves %q out:\n%s", want, text)
		}
	}
	if !strings.Contains(MustParse("SO4^2-").Render(), "charge    -2") {
		t.Errorf("Render() of an ion does not print its charge")
	}
}
