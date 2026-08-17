package balance

import (
	"math"
	"strings"
	"testing"

	"retort/internal/reaction"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func same(got []int64, want ...int64) bool {
	if len(got) != len(want) {
		return false
	}
	for at := range want {
		if got[at] != want[at] {
			return false
		}
	}
	return true
}

func mustBalance(t *testing.T, text string) *Balanced {
	t.Helper()
	held, err := BalanceText(text)
	if err != nil {
		t.Fatalf("BalanceText(%s): %v", text, err)
	}
	return held
}

func TestBalanceRust(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	if !same(held.Coefficients, 4, 3, 2) {
		t.Fatalf("Coefficients = %v, want [4 3 2]", held.Coefficients)
	}
	if got := held.Equation(); got != "4 Fe + 3 O2 -> 2 Fe2O3" {
		t.Fatalf("Equation() = %q", got)
	}
	if got := strings.Join(held.Elements, ","); got != "Fe,O" {
		t.Errorf("Elements = %s, want Fe,O", got)
	}
	if held.Rank != 2 || held.Freedom != 1 {
		t.Errorf("rank %d over freedom %d, want 2 and 1", held.Rank, held.Freedom)
	}
	if held.Ionic {
		t.Errorf("Ionic = true")
	}
	if held.Len() != 3 {
		t.Errorf("Len() = %d, want 3", held.Len())
	}
	if held.Coefficient(1) != 3 {
		t.Errorf("Coefficient(1) = %d, want 3", held.Coefficient(1))
	}
	if ok, why := held.Check(); !ok {
		t.Errorf("Check() = false: %s", why)
	}
	if ok, why := held.Lowest(); !ok {
		t.Errorf("Lowest() = false: %s", why)
	}
	if ok, why := held.Intact(); !ok {
		t.Errorf("Intact() = false: %s", why)
	}
	if ok, why := held.Agrees(); !ok {
		t.Errorf("Agrees() = false where nothing was written to disagree with: %s", why)
	}
	left, right := held.SideMass()
	if !near(left, 319.374) || !near(right, 319.374) {
		t.Errorf("SideMass() = %v and %v, want 319.374 both", left, right)
	}
	if got := strings.Join(held.Labels(), ","); got != "Fe,O2,Fe2O3" {
		t.Errorf("Labels() = %s", got)
	}
	built := held.Matrix()
	if built.Rows() != 2 || built.Cols() != 3 {
		t.Errorf("Matrix() is %dx%d, want 2x3", built.Rows(), built.Cols())
	}
	if built.At(0, 0).RatString() != "1" || built.At(0, 2).RatString() != "-2" {
		t.Errorf("the matrix has the right side positive")
	}
}

func TestBalanceThermite(t *testing.T) {
	held := mustBalance(t, "Al + Fe2O3 -> Al2O3 + Fe")
	if got := held.Equation(); got != "2 Al + Fe2O3 -> Al2O3 + 2 Fe" {
		t.Fatalf("Equation() = %q", got)
	}
	if held.Rank != 3 || held.Freedom != 1 {
		t.Errorf("rank %d over freedom %d, want 3 and 1", held.Rank, held.Freedom)
	}
	if ok, why := held.Check(); !ok {
		t.Errorf("Check() = false: %s", why)
	}
	if ok, why := held.Lowest(); !ok {
		t.Errorf("Lowest() = false: %s", why)
	}
}

func TestBalanceHydrate(t *testing.T) {
	held := mustBalance(t, "CuSO4·5H2O -> CuSO4 + 5H2O")
	if !same(held.Coefficients, 1, 1, 5) {
		t.Fatalf("Coefficients = %v, want [1 1 5]", held.Coefficients)
	}
	if got := held.Equation(); got != "CuSO4·5H2O -> CuSO4 + 5 H2O" {
		t.Fatalf("Equation() = %q", got)
	}
	left, right := held.SideMass()
	if !near(left, right) {
		t.Errorf("SideMass() = %v and %v, and the two should be the same", left, right)
	}
	if !near(left, 249.677) {
		t.Errorf("a turn of the equation weighs %v g, want 249.677", left)
	}
}

func TestBalanceIons(t *testing.T) {
	held := mustBalance(t, "MnO4^- + Fe^2+ + H^+ -> Mn^2+ + Fe^3+ + H2O")
	if !same(held.Coefficients, 1, 5, 8, 1, 5, 4) {
		t.Fatalf("Coefficients = %v, want [1 5 8 1 5 4]", held.Coefficients)
	}
	if !held.Ionic {
		t.Fatalf("an equation of ions is not ionic")
	}
	if got := held.Elements[len(held.Elements)-1]; got != ChargeRow {
		t.Fatalf("the last row of the matrix is %q, want %q", got, ChargeRow)
	}
	if held.Rank != 5 || held.Freedom != 1 {
		t.Errorf("rank %d over freedom %d, want 5 and 1", held.Rank, held.Freedom)
	}
	if ok, why := held.Check(); !ok {
		t.Errorf("Check() = false: %s", why)
	}
	left, right := held.SideMass()
	if !near(left, 406.223) || !near(right, 406.223) {
		t.Errorf("SideMass() = %v and %v, want 406.223 both", left, right)
	}
}

func TestSideMassLeavesTheFormulasAlone(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	before := make([]float64, 0, held.Len())
	for _, one := range held.Reaction.Species() {
		before = append(before, one.Formula.Mass())
	}
	held.SideMass()
	held.SideMass()
	for at, one := range held.Reaction.Species() {
		if !near(one.Formula.Mass(), before[at]) {
			t.Errorf("%s weighed %v g/mol and after two mass balances weighs %v",
				one.Text, before[at], one.Formula.Mass())
		}
	}
	if ok, why := held.Intact(); !ok {
		t.Errorf("Intact() = false after a mass balance: %s", why)
	}
	if ok, why := held.Check(); !ok {
		t.Errorf("Check() = false after a mass balance: %s", why)
	}
	left, right := held.SideMass()
	if !near(left, 319.374) || !near(right, 319.374) {
		t.Errorf("SideMass() came back %v and %v the third time, want 319.374 both", left, right)
	}
}

func TestAgreesWithWhatWasWritten(t *testing.T) {
	held := mustBalance(t, "4 Fe + 3 O2 -> 2 Fe2O3")
	if ok, why := held.Agrees(); !ok {
		t.Fatalf("Agrees() = false where the equation was written balanced: %s", why)
	}
	other := mustBalance(t, "2 Fe + 3 O2 -> 2 Fe2O3")
	ok, why := other.Agrees()
	if ok {
		t.Fatalf("Agrees() = true where two irons were written and four are wanted")
	}
	if !strings.Contains(why, "written with 2") || !strings.Contains(why, "wants 4") {
		t.Errorf("Agrees() says %q", why)
	}
	if !same(other.Coefficients, 4, 3, 2) {
		t.Errorf("what was written changed the answer: %v", other.Coefficients)
	}
}

func TestLowestCatchesAMultiple(t *testing.T) {
	parsed, err := reaction.Parse("Fe + O2 -> Fe2O3")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	held := &Balanced{
		Reaction:     parsed,
		Coefficients: []int64{8, 6, 4},
		Elements:     []string{"Fe", "O"},
	}
	if ok, why := held.Check(); !ok {
		t.Fatalf("8 Fe + 6 O2 -> 4 Fe2O3 does balance: %s", why)
	}
	ok, why := held.Lowest()
	if ok {
		t.Fatalf("Lowest() = true for a set of coefficients that all divide by two")
	}
	if !strings.Contains(why, "divides by 2") {
		t.Errorf("Lowest() says %q", why)
	}
	left, right := held.SideMass()
	if !near(left, 638.748) || !near(right, 638.748) {
		t.Errorf("SideMass() = %v and %v, want twice 319.374", left, right)
	}
}

func TestCheckCatchesAnImbalance(t *testing.T) {
	parsed, err := reaction.Parse("Fe + O2 -> Fe2O3")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	held := &Balanced{
		Reaction:     parsed,
		Coefficients: []int64{2, 3, 2},
		Elements:     []string{"Fe", "O"},
	}
	ok, why := held.Check()
	if ok {
		t.Fatalf("Check() = true for 2 Fe + 3 O2 -> 2 Fe2O3")
	}
	if !strings.Contains(why, "iron") || !strings.Contains(why, "2 on the left") {
		t.Errorf("Check() says %q, want it to name the element", why)
	}
}

func TestBalanceRefuses(t *testing.T) {
	cases := []struct {
		text string
		says string
	}{
		{"Fe -> O2", "cannot be balanced"},
		{"C + O2 -> CO + CO2", "does not determine its own coefficients"},
		{"H2 + O2 -> H2O2 + H2O", "does not determine its own coefficients"},
		{"CO2 + O2 -> CO", "with every coefficient positive"},
		{"Fe + O2", "has no arrow in it"},
		{"Fe + Xx -> Fe2O3", "not an element"},
	}
	for _, one := range cases {
		held, err := BalanceText(one.text)
		if err == nil {
			t.Errorf("BalanceText(%q) came back with %s and no error", one.text, held.Equation())
			continue
		}
		if !strings.Contains(err.Error(), one.says) {
			t.Errorf("BalanceText(%q) says %q, want it to mention %q", one.text, err, one.says)
		}
	}
	if _, err := Balance(nil); err == nil {
		t.Errorf("Balance(nil) came back without an error")
	}
}

func TestAmbiguityNamesTwoOfTheBalancings(t *testing.T) {
	_, err := BalanceText("C + O2 -> CO + CO2")
	if err == nil {
		t.Fatalf("carbon burning to both oxides came back with one answer")
	}
	text := err.Error()
	if !strings.Contains(text, "independent balancing(s)") {
		t.Errorf("the reason says %q", text)
	}
	if strings.Count(text, "->") < 2 {
		t.Errorf("the reason should show two of the balancings, and says %q", text)
	}
	if !strings.Contains(text, "say which of them is wanted") {
		t.Errorf("the reason should say what to do about it, and says %q", text)
	}
}

func TestRender(t *testing.T) {
	text := mustBalance(t, "Fe + O2 -> Fe2O3").Render()
	for _, want := range []string{
		"4 Fe + 3 O2 -> 2 Fe2O3",
		"2 element(s) over 3 substance(s)",
		"rank 2",
		"1 independent balancing(s)",
		"319.3740",
		"Fe2O3",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Render() leaves %q out:\n%s", want, text)
		}
	}
	ionic := mustBalance(t, "MnO4^- + Fe^2+ + H^+ -> Mn^2+ + Fe^3+ + H2O").Render()
	if !strings.Contains(ionic, "the charge balances as well as the elements") {
		t.Errorf("Render() of an ionic equation says nothing about the charge:\n%s", ionic)
	}
	written := mustBalance(t, "2 Fe + 3 O2 -> 2 Fe2O3").Render()
	if !strings.Contains(written, "does not balance") {
		t.Errorf("Render() says nothing about the coefficients that were written:\n%s", written)
	}
}
