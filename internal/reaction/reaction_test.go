package reaction

import (
	"strings"
	"testing"
)

func texts(held []Species) string {
	out := make([]string, 0, len(held))
	for _, one := range held {
		out = append(out, one.Text)
	}
	return strings.Join(out, ",")
}

func TestParseTwoSides(t *testing.T) {
	held, err := Parse("Fe + O2 -> Fe2O3")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if held.Len() != 3 || held.Lefts() != 2 {
		t.Fatalf("Len() = %d and Lefts() = %d, want 3 and 2", held.Len(), held.Lefts())
	}
	if held.Arrow != "->" {
		t.Errorf("Arrow = %q, want ->", held.Arrow)
	}
	if got := texts(held.Species()); got != "Fe,O2,Fe2O3" {
		t.Errorf("Species() = %s, want Fe,O2,Fe2O3", got)
	}
	if got := texts(held.Reactants()); got != "Fe,O2" {
		t.Errorf("Reactants() = %s, want Fe,O2", got)
	}
	if got := texts(held.Products()); got != "Fe2O3" {
		t.Errorf("Products() = %s, want Fe2O3", got)
	}
	if held.At(0).Side != Left || held.At(2).Side != Right {
		t.Errorf("the sides came out wrong")
	}
	if held.Sign(0) != 1 || held.Sign(1) != 1 || held.Sign(2) != -1 {
		t.Errorf("Sign() = %d,%d,%d, want 1,1,-1", held.Sign(0), held.Sign(1), held.Sign(2))
	}
	if got := strings.Join(held.Elements(), ","); got != "Fe,O" {
		t.Errorf("Elements() = %s, want Fe,O in the order they were written", got)
	}
	if held.Ionic() {
		t.Errorf("Fe + O2 -> Fe2O3 is not ionic")
	}
	if held.Given() {
		t.Errorf("Given() should be false where no coefficient was written")
	}
	if got := held.Render(); got != "Fe + O2 -> Fe2O3" {
		t.Errorf("Render() = %q", got)
	}
}

func TestSidesAreTheCallersOwnCopies(t *testing.T) {
	held := mustParse(t, "Fe + O2 -> Fe2O3")
	species := held.Species()
	species[0].Text = "wrecked"
	if held.At(0).Text != "Fe" {
		t.Fatalf("Species() handed out the equation's own list")
	}
	left := held.Reactants()
	left[0].Text = "wrecked"
	right := held.Products()
	right[0].Text = "wrecked"
	if held.At(0).Text != "Fe" || held.At(2).Text != "Fe2O3" {
		t.Fatalf("Reactants() or Products() handed out the equation's own list")
	}
}

func TestArrows(t *testing.T) {
	cases := map[string]string{
		"Fe + O2 -> Fe2O3":  "->",
		"Fe + O2 --> Fe2O3": "-->",
		"Fe + O2 => Fe2O3":  "=>",
		"Fe + O2 <=> Fe2O3": "<=>",
		"Fe + O2 = Fe2O3":   "=",
		"Fe + O2 → Fe2O3":   "→",
		"Fe + O2 ⟶ Fe2O3":   "⟶",
		"Fe + O2 ⇌ Fe2O3":   "⇌",
	}
	for text, arrow := range cases {
		held, err := Parse(text)
		if err != nil {
			t.Errorf("Parse(%s): %v", text, err)
			continue
		}
		if held.Arrow != arrow {
			t.Errorf("Parse(%s).Arrow = %q, want %q", text, held.Arrow, arrow)
		}
		if held.Len() != 3 || held.Lefts() != 2 {
			t.Errorf("Parse(%s) came out %d over %d", text, held.Len(), held.Lefts())
		}
		if got := held.Render(); got != "Fe + O2 "+arrow+" Fe2O3" {
			t.Errorf("Parse(%s).Render() = %q", text, got)
		}
	}
}

func TestWrittenCoefficientsAreRememberedAndNotObeyed(t *testing.T) {
	held := mustParse(t, "4 Fe + 3 O2 -> 2 Fe2O3")
	if !held.Given() {
		t.Fatalf("Given() = false where every substance carries a coefficient")
	}
	want := []int{4, 3, 2}
	for at, one := range held.Species() {
		if one.Given != want[at] {
			t.Errorf("species %d was written with %d, want %d", at, one.Given, want[at])
		}
	}
	if got := texts(held.Species()); got != "Fe,O2,Fe2O3" {
		t.Errorf("Species() = %s, want the coefficients taken off", got)
	}
	if got := held.Render(); got != "4 Fe + 3 O2 -> 2 Fe2O3" {
		t.Errorf("Render() = %q", got)
	}
}

func TestGivenIsAllOrNothing(t *testing.T) {
	held := mustParse(t, "4 Fe + O2 -> 2 Fe2O3")
	if held.Given() {
		t.Fatalf("Given() = true where one substance carries no coefficient")
	}
	if got := held.Render(); got != "4 Fe + O2 -> 2 Fe2O3" {
		t.Errorf("Render() = %q", got)
	}
}

func TestWithCoefficients(t *testing.T) {
	held := mustParse(t, "Fe + O2 -> Fe2O3")
	if got := held.WithCoefficients([]int64{4, 3, 2}); got != "4 Fe + 3 O2 -> 2 Fe2O3" {
		t.Errorf("WithCoefficients() = %q", got)
	}
	if got := held.WithCoefficients([]int64{1, 1, 1}); got != "Fe + O2 -> Fe2O3" {
		t.Errorf("a coefficient of one is not written: %q", got)
	}
	if got := held.WithCoefficients([]int64{4, 3}); got != held.Render() {
		t.Errorf("WithCoefficients() of the wrong length = %q, want the equation as written", got)
	}
}

func TestIonic(t *testing.T) {
	held := mustParse(t, "MnO4^- + Fe^2+ + H^+ -> Mn^2+ + Fe^3+ + H2O")
	if !held.Ionic() {
		t.Fatalf("an equation of ions is not ionic")
	}
	if held.Len() != 6 || held.Lefts() != 3 {
		t.Fatalf("Len() = %d and Lefts() = %d, want 6 and 3", held.Len(), held.Lefts())
	}
	if got := texts(held.Species()); got != "MnO4^-,Fe^2+,H^+,Mn^2+,Fe^3+,H2O" {
		t.Fatalf("Species() = %s: a plus inside a charge is not a plus between substances", got)
	}
	if got := strings.Join(held.Elements(), ","); got != "Mn,O,Fe,H" {
		t.Errorf("Elements() = %s, want Mn,O,Fe,H", got)
	}
	if got := held.At(1).Formula.Charge(); got != 2 {
		t.Errorf("Fe^2+ carries %d, want 2", got)
	}
}

func TestSpeciesString(t *testing.T) {
	if got := (Species{Text: "Fe", Given: 0}).String(); got != "Fe" {
		t.Errorf("a substance with no coefficient prints as %q", got)
	}
	if got := (Species{Text: "Fe", Given: 1}).String(); got != "Fe" {
		t.Errorf("a coefficient of one is not printed: %q", got)
	}
	if got := (Species{Text: "Fe", Given: 4}).String(); got != "4 Fe" {
		t.Errorf("a substance with a coefficient prints as %q, want 4 Fe", got)
	}
}

func TestParseRefuses(t *testing.T) {
	cases := []struct {
		text string
		says string
	}{
		{"", "there is no equation to read"},
		{"Fe + O2", "has no arrow in it"},
		{"Fe -> O2 -> H2", "more than one arrow"},
		{" -> H2O", "nothing on its left side"},
		{"H2O ->", "nothing on its right side"},
		{"Fe +  + O2 -> Fe2O3", "empty substance"},
		{"1001 H2 -> H2", "past the 1000"},
		{"Fe + Xx -> Fe2O3", "not an element"},
		{"Fe + Ca(OH2 -> Fe2O3", "never closes it"},
	}
	for _, one := range cases {
		held, err := Parse(one.text)
		if err == nil {
			t.Errorf("Parse(%q) came back with %s and no error", one.text, held.Render())
			continue
		}
		if !strings.Contains(err.Error(), one.says) {
			t.Errorf("Parse(%q) says %q, want it to mention %q", one.text, err, one.says)
		}
	}
}

func TestCoefficientReading(t *testing.T) {
	cases := []struct {
		text  string
		given int
		body  string
	}{
		{"Fe", 0, "Fe"},
		{"4 Fe", 4, "Fe"},
		{"12H2O", 12, "H2O"},
		{"2", 0, "2"},
	}
	for _, one := range cases {
		given, body := coefficient(one.text)
		if given != one.given || body != one.body {
			t.Errorf("coefficient(%q) = %d, %q, want %d, %q",
				one.text, given, body, one.given, one.body)
		}
	}
}

func mustParse(t *testing.T, text string) *Reaction {
	t.Helper()
	held, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%s): %v", text, err)
	}
	return held
}
