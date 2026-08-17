package catalogue

import (
	"strings"
	"testing"
)

func TestNamesAreInOrderAndComplete(t *testing.T) {
	got := Names()
	want := []string{
		"blue-vitriol",
		"burning-carbon",
		"limewater",
		"permanganate",
		"rust",
		"thermite",
		"twice-written",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
}

func TestOfIgnoresCaseAndSpace(t *testing.T) {
	for _, text := range []string{"rust", "RUST", " Rust ", "\trust\n"} {
		held := Of(text)
		if held == nil {
			t.Errorf("Of(%q) came back nil", text)
			continue
		}
		if held.Name != "rust" {
			t.Errorf("Of(%q).Name = %q, want rust", text, held.Name)
		}
	}
	if held := Of("nosuch"); held != nil {
		t.Errorf("Of(nosuch) = %+v, want nil", *held)
	}
	if held := Of(""); held != nil {
		t.Errorf("Of() with no name = %+v, want nil", *held)
	}
}

func TestEveryEntryIsFilledIn(t *testing.T) {
	for _, name := range Names() {
		held := Of(name)
		if held.Name != name {
			t.Errorf("the entry filed under %q calls itself %q", name, held.Name)
		}
		if strings.TrimSpace(held.About) == "" {
			t.Errorf("%s says nothing about itself", name)
		}
		if strings.TrimSpace(held.Equation) == "" {
			t.Errorf("%s carries no equation", name)
		}
		if held.Target != "" && len(held.Amounts) > 0 {
			t.Errorf("%s works both forwards and backwards, which is one way too many", name)
		}
		if held.Target != "" && held.Wanted <= 0 {
			t.Errorf("%s wants %v g of %s", name, held.Wanted, held.Target)
		}
		if held.Weighed != "" && held.Actual <= 0 {
			t.Errorf("%s weighed %v g of %s", name, held.Actual, held.Weighed)
		}
		for text, grams := range held.Amounts {
			if grams <= 0 {
				t.Errorf("%s supplies %v g of %s", name, grams, text)
			}
		}
	}
}

func TestBalancingLeavesTheCautionaryOneOut(t *testing.T) {
	got := Balancing()
	if strings.Join(got, ",") != "blue-vitriol,limewater,permanganate,rust,thermite,twice-written" {
		t.Fatalf("Balancing() = %v", got)
	}
	if Of("burning-carbon").Balances {
		t.Errorf("burning-carbon determines its own coefficients after all?")
	}
}

func TestTheAwkwardOnesAreThere(t *testing.T) {
	backwards := 0
	weighed := 0
	ionic := 0
	for _, name := range Names() {
		held := Of(name)
		if held.Target != "" {
			backwards++
		}
		if held.Weighed != "" {
			weighed++
		}
		if strings.Contains(held.Equation, "^") {
			ionic++
		}
	}
	if backwards == 0 {
		t.Errorf("no example is worked backwards from a product")
	}
	if weighed == 0 {
		t.Errorf("no example has a mass weighed back for a percentage yield")
	}
	if ionic == 0 {
		t.Errorf("no example is an equation of ions")
	}
	if got := Of("limewater"); got.Target != "CO2" || got.Wanted != 10 {
		t.Errorf("limewater wants %v g of %q", got.Wanted, got.Target)
	}
	if got := Of("blue-vitriol"); got.Weighed != "CuSO4" || got.Actual != 150 {
		t.Errorf("blue-vitriol weighed %v g of %q", got.Actual, got.Weighed)
	}
}

func TestRenderNamesEveryExample(t *testing.T) {
	text := Render()
	for _, name := range Names() {
		if !strings.Contains(text, name) {
			t.Errorf("Render() leaves %s out:\n%s", name, text)
		}
		if !strings.Contains(text, Of(name).Equation) {
			t.Errorf("Render() leaves the equation of %s out", name)
		}
	}
}
