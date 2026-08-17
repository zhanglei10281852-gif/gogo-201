package formula_test

import (
	"math"
	"strings"
	"testing"

	"retort/internal/balance"
	"retort/internal/formula"
)

func about(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// TestTheElementsOfAFormulaAreNotTheFormulasOwn covers what a formula has to promise
// about the list it hands out. A formula is a piece of writing: Fe2(SO4)3 is two irons,
// three sulfurs and twelve oxygens, and it stays that whatever anybody does with the
// answer to what it is made of.
//
// The ordinary thing to do with that answer is to multiply it up. A turn of a balanced
// equation puts four irons through where the formula says one, so working out what a
// turn weighs means taking the counts of each substance and scaling them by its
// coefficient. Scaling a list in Go is done by writing into it, which is the plain way
// to do it and is ruinous to a list that belongs to somebody else: the formula is left
// holding the counts of a coefficient's worth of itself, and nothing anywhere says so.
// Every mass taken from it afterwards is a multiple of the right one, the mass balance
// closes because both sides were scaled, and the equation still reads as it was
// written. Only the numbers are wrong.
func TestTheElementsOfAFormulaAreNotTheFormulasOwn(t *testing.T) {
	held := formula.MustParse("Fe2(SO4)3")
	before, mass, atoms := held.Canonical(), held.Mass(), held.Atoms()
	if before != "Fe2S3O12" || !about(mass, 399.858) || atoms != 17 {
		t.Fatalf("the formula reads %s at %v g/mol over %d atom(s)", before, mass, atoms)
	}

	// Multiplying up what came back, however many times over, leaves the formula alone.
	for _, factor := range []int{2, 3, 7, 1000} {
		scaled := held.Elements()
		if len(scaled) != 3 {
			t.Fatalf("Elements() has %d entries, want 3", len(scaled))
		}
		for at := range scaled {
			scaled[at].N *= factor
		}
		if got := held.Canonical(); got != before {
			t.Fatalf("after multiplying the elements by %d the formula reads %s, want %s",
				factor, got, before)
		}
		if got := held.Mass(); !about(got, mass) {
			t.Fatalf("after multiplying the elements by %d the formula weighs %v g/mol, want %v",
				factor, got, mass)
		}
		if got := held.Atoms(); got != atoms {
			t.Fatalf("after multiplying the elements by %d the formula has %d atom(s), want %d",
				factor, got, atoms)
		}
		if got := held.Count("Fe"); got != 2 {
			t.Fatalf("after multiplying the elements by %d there are %d irons, want 2", factor, got)
		}
	}

	// Nor does writing over what came back, or sorting it, or emptying it.
	wrecked := held.Elements()
	wrecked[0] = wrecked[2]
	wrecked[1].Symbol = "Zz"
	if got := held.Canonical(); got != before {
		t.Fatalf("writing over what came back left the formula reading %s, want %s", got, before)
	}
	sorted := held.Sorted()
	for at := range sorted {
		sorted[at].N = 0
	}
	if got := held.Canonical(); got != before {
		t.Fatalf("sorting what came back left the formula reading %s, want %s", got, before)
	}
	if got := held.Composition(); len(got) != 3 || got[0].Symbol != "Fe" || got[0].N != 2 {
		t.Fatalf("the composition reads %+v", got)
	}
	one, two := held.Elements(), held.Elements()
	one[0].N = 99
	if two[0].N == 99 {
		t.Fatalf("the elements handed out twice came back as one list")
	}

	// And a mass balance, which is the caller that multiplies the counts up, leaves
	// every substance of the equation the substance it was written as. Ask it three
	// times over and get the same answer three times.
	eq, err := balance.BalanceText("Fe + O2 -> Fe2O3")
	if err != nil {
		t.Fatalf("BalanceText: %v", err)
	}
	want := map[string]float64{"Fe": 55.845, "O2": 31.998, "Fe2O3": 159.687}
	counts := map[string]int{"Fe": 1, "O2": 2, "Fe2O3": 5}
	for round := 1; round <= 3; round++ {
		left, right := eq.SideMass()
		if !about(left, 319.374) || !about(right, 319.374) {
			t.Fatalf("round %d: a turn of the equation weighs %v g on the left and %v on the right, want 319.374 both",
				round, left, right)
		}
		for _, one := range eq.Reaction.Species() {
			flat := one.Formula.Canonical()
			if got, is := want[flat]; !is {
				t.Fatalf("round %d: the equation holds %s, which is not one of its substances", round, flat)
			} else if !about(one.Formula.Mass(), got) {
				t.Fatalf("round %d: %s weighs %v g/mol, want %v",
					round, flat, one.Formula.Mass(), got)
			}
			if got := one.Formula.Atoms(); got != counts[flat] {
				t.Fatalf("round %d: %s has %d atom(s), want %d", round, flat, got, counts[flat])
			}
		}
		if ok, why := eq.Intact(); !ok {
			t.Fatalf("round %d: a substance is no longer what was written: %s", round, why)
		}
		if ok, why := eq.Check(); !ok {
			t.Fatalf("round %d: the coefficients no longer balance the equation: %s", round, why)
		}
		if got := eq.Equation(); got != "4 Fe + 3 O2 -> 2 Fe2O3" {
			t.Fatalf("round %d: the balanced equation reads %q", round, got)
		}
	}

	// The report of a balancing prints the mass balance and then the molar masses, and
	// the two have to be the masses of what was written.
	text := eq.Render()
	for _, line := range []string{
		"4 Fe + 3 O2 -> 2 Fe2O3",
		"319.3740 g on the left and 319.3740 g on the right",
		"55.8450",
		"31.9980",
		"159.6870",
	} {
		if !strings.Contains(text, line) {
			t.Fatalf("the report leaves %q out:\n%s", line, text)
		}
	}

	// A hydrate is the same case with more in it, and its water is not multiplied up
	// either.
	hydrate, err := balance.BalanceText("CuSO4·5H2O -> CuSO4 + 5H2O")
	if err != nil {
		t.Fatalf("BalanceText: %v", err)
	}
	for round := 1; round <= 3; round++ {
		in, out := hydrate.SideMass()
		if !about(in, 249.677) || !about(out, 249.677) {
			t.Fatalf("round %d: the hydrate weighs %v g in and %v g out, want 249.677 both",
				round, in, out)
		}
		if got := hydrate.Reaction.At(0).Formula.Count("O"); got != 9 {
			t.Fatalf("round %d: the hydrate has %d oxygens in it, want 9", round, got)
		}
		if got := hydrate.Reaction.At(2).Formula.Canonical(); got != "H2O" {
			t.Fatalf("round %d: the water of the equation reads %s", round, got)
		}
		if ok, why := hydrate.Intact(); !ok {
			t.Fatalf("round %d: %s", round, why)
		}
	}
}
