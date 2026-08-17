package element

import (
	"strings"
	"testing"
)

func TestOfIsCaseSignificant(t *testing.T) {
	iron := Of("Fe")
	if iron == nil {
		t.Fatalf("Of(Fe) came back nil")
	}
	if iron.Number != 26 || iron.Name != "iron" {
		t.Fatalf("Of(Fe) = %+v, want number 26 named iron", *iron)
	}
	if held := Of("FE"); held != nil {
		t.Fatalf("Of(FE) = %+v, want nil because symbols are case-significant", *held)
	}
	if held := Of("fe"); held != nil {
		t.Fatalf("Of(fe) = %+v, want nil", *held)
	}
	if Of("Co") == nil || Of("CO") != nil {
		t.Fatalf("Co is cobalt and CO is not an element")
	}
}

func TestWeights(t *testing.T) {
	cases := map[string]float64{
		"H":  1.008,
		"O":  15.999,
		"Fe": 55.845,
		"Cu": 63.546,
		"Cl": 35.45,
	}
	for symbol, want := range cases {
		if got := Weight(symbol); got != want {
			t.Errorf("Weight(%s) = %v, want %v", symbol, got, want)
		}
	}
	if got := Weight("Xx"); got != 0 {
		t.Errorf("Weight of an unknown symbol = %v, want 0", got)
	}
}

func TestTableShape(t *testing.T) {
	if Count() != 40 {
		t.Fatalf("Count() = %d, want 40", Count())
	}
	if Longest() != 2 {
		t.Fatalf("Longest() = %d, want 2", Longest())
	}
	all := All()
	if len(all) != Count() {
		t.Fatalf("All() has %d, want %d", len(all), Count())
	}
	for at := 1; at < len(all); at++ {
		if all[at].Number <= all[at-1].Number {
			t.Fatalf("All() is not in atomic number order at %d: %d then %d",
				at, all[at-1].Number, all[at].Number)
		}
	}
	all[0].Symbol = "wrecked"
	if Symbols()[0] != "H" {
		t.Fatalf("All() handed out the table itself: Symbols()[0] = %q", Symbols()[0])
	}
}

func TestNearestPointsAtTheCase(t *testing.T) {
	if got := Nearest("FE"); len(got) != 1 || got[0] != "Fe" {
		t.Fatalf("Nearest(FE) = %v, want [Fe]", got)
	}
	if got := Nearest("Fe"); len(got) != 0 {
		t.Fatalf("Nearest(Fe) = %v, want nothing because Fe is itself known", got)
	}
	if got := Nearest("Zz"); len(got) != 0 {
		t.Fatalf("Nearest(Zz) = %v, want nothing", got)
	}
}

func TestRenderNamesEveryElement(t *testing.T) {
	text := Render()
	if !strings.Contains(text, "elements  40") {
		t.Errorf("Render() does not say how many elements there are:\n%s", text)
	}
	for _, symbol := range Symbols() {
		if !strings.Contains(text, symbol) {
			t.Errorf("Render() leaves %s out", symbol)
		}
	}
}
