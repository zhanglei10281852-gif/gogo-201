package stoich

import (
	"math"
	"strings"
	"testing"

	"retort/internal/balance"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9*math.Max(1, math.Abs(a)) }

func mustBalance(t *testing.T, text string) *balance.Balanced {
	t.Helper()
	held, err := balance.BalanceText(text)
	if err != nil {
		t.Fatalf("BalanceText(%s): %v", text, err)
	}
	return held
}

func TestFromReactantsWithOneReagentGiven(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	plan, err := FromReactants(held, []Amount{{Formula: "Fe", Grams: 100}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if plan.Backwards {
		t.Errorf("Backwards = true for a plan worked from the reagents")
	}
	if plan.Limiting == nil {
		t.Fatalf("Limiting came back nil where an amount was supplied")
	}
	if plan.Limiting.Formula != "Fe" {
		t.Errorf("Limiting is %s, want Fe", plan.Limiting.Formula)
	}
	if !near(plan.Extent, 0.44766765153550003) {
		t.Errorf("Extent = %v, want 0.44766765153550003", plan.Extent)
	}
	if len(plan.Supplied) != 2 {
		t.Fatalf("Supplied has %d entries, want 2", len(plan.Supplied))
	}
	if plan.Supplied[0].Excess || !plan.Supplied[1].Excess {
		t.Errorf("the iron was supplied and the oxygen is in plenty: %+v", plan.Supplied)
	}
	if !near(plan.Supplied[0].Moles, 1.7906706061420001) {
		t.Errorf("the iron came to %v mol, want 1.7906706061420001", plan.Supplied[0].Moles)
	}
	made, ok := plan.Product("Fe2O3")
	if !ok {
		t.Fatalf("the plan makes no Fe2O3")
	}
	if made.Coefficient != 2 || !near(made.Moles, 0.8953353030710001) {
		t.Errorf("Fe2O3 comes off at %d per turn and %v mol", made.Coefficient, made.Moles)
	}
	if !near(made.Grams, 142.9734085414988) {
		t.Errorf("Fe2O3 comes off at %v g, want 142.9734085414988", made.Grams)
	}
	if !near(plan.Yield(), 142.9734085414988) {
		t.Errorf("Yield() = %v", plan.Yield())
	}
	if !near(plan.Consumed(), plan.Yield()) {
		t.Errorf("Consumed() = %v and Yield() = %v, and the two should be the same",
			plan.Consumed(), plan.Yield())
	}
	if ok, why := plan.Closes(); !ok {
		t.Errorf("Closes() = false: %s", why)
	}
	if len(plan.Leftover) != 0 {
		t.Errorf("Leftover = %+v, want nothing where only the limiting reagent was supplied", plan.Leftover)
	}
	if _, ok := plan.Product("H2O"); ok {
		t.Errorf("the plan makes water?")
	}
}

func TestFromReactantsFindsTheShortOne(t *testing.T) {
	held := mustBalance(t, "Al + Fe2O3 -> Al2O3 + Fe")
	plan, err := FromReactants(held, []Amount{
		{Formula: "Al", Grams: 27},
		{Formula: "Fe2O3", Grams: 500},
	})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if plan.Limiting == nil || plan.Limiting.Formula != "Al" {
		t.Fatalf("Limiting = %+v, want the aluminium", plan.Limiting)
	}
	if !near(plan.Extent, 0.5003335557038026) {
		t.Errorf("Extent = %v, want 0.5003335557038026", plan.Extent)
	}
	if !near(plan.Yield(), 106.89676450967312) {
		t.Errorf("Yield() = %v, want 106.89676450967312", plan.Yield())
	}
	if len(plan.Leftover) != 1 {
		t.Fatalf("Leftover has %d entries, want the oxide left over", len(plan.Leftover))
	}
	if plan.Leftover[0].Formula != "Fe2O3" {
		t.Errorf("Leftover[0] is %s, want Fe2O3", plan.Leftover[0].Formula)
	}
	if !near(plan.Leftover[0].Grams, 420.1032354903269) {
		t.Errorf("%v g of the oxide is left, want 420.1032354903269", plan.Leftover[0].Grams)
	}
	if !near(plan.Leftover[0].Moles, 2.6307917080935006) {
		t.Errorf("%v mol of the oxide is left", plan.Leftover[0].Moles)
	}
	if ok, why := plan.Closes(); !ok {
		t.Errorf("Closes() = false: %s", why)
	}
}

func TestAmountsInMolesAreTheSameAsInGrams(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	byGrams, err := FromReactants(held, []Amount{{Formula: "Fe", Grams: 111.69}})
	if err != nil {
		t.Fatalf("FromReactants by grams: %v", err)
	}
	byMoles, err := FromReactants(held, []Amount{{Formula: "Fe", Moles: 2}})
	if err != nil {
		t.Fatalf("FromReactants by moles: %v", err)
	}
	if !near(byGrams.Extent, byMoles.Extent) {
		t.Errorf("111.69 g of iron gives an extent of %v and two moles gives %v",
			byGrams.Extent, byMoles.Extent)
	}
	if !near(byMoles.Supplied[0].Grams, 111.69) {
		t.Errorf("two moles of iron weighs %v g, want 111.69", byMoles.Supplied[0].Grams)
	}
	if !near(byGrams.Supplied[0].Moles, 2) {
		t.Errorf("111.69 g of iron is %v mol, want 2", byGrams.Supplied[0].Moles)
	}
}

func TestAReagentIsFoundByWhatItIsAndNotHowItIsWritten(t *testing.T) {
	held := mustBalance(t, "Fe2(SO4)3 + 3 Ca(OH)2 -> 2 Fe(OH)3 + 3 CaSO4")
	plan, err := FromReactants(held, []Amount{{Formula: "Fe2S3O12", Grams: 399.858}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if plan.Limiting == nil || plan.Limiting.Formula != "Fe2S3O12" {
		t.Fatalf("Limiting = %+v", plan.Limiting)
	}
	if !near(plan.Extent, 1) {
		t.Errorf("Extent = %v, want 1", plan.Extent)
	}
}

func TestFromProductWorksBackwards(t *testing.T) {
	held := mustBalance(t, "CaCO3 + HCl -> CaCl2 + H2O + CO2")
	plan, err := FromProduct(held, Amount{Formula: "CO2", Grams: 10})
	if err != nil {
		t.Fatalf("FromProduct: %v", err)
	}
	if !plan.Backwards {
		t.Errorf("Backwards = false for a plan worked from a wanted product")
	}
	if plan.Target != "CO2" {
		t.Errorf("Target = %q, want CO2", plan.Target)
	}
	if plan.Limiting != nil {
		t.Errorf("Limiting = %+v, want nil: nothing has been put in, so nothing runs out",
			*plan.Limiting)
	}
	if !near(plan.Extent, 0.22722624917630485) {
		t.Errorf("Extent = %v, want 0.22722624917630485", plan.Extent)
	}
	made, ok := plan.Product("CO2")
	if !ok || !near(made.Grams, 10) {
		t.Errorf("the plan makes %v g of the gas, want the 10 that was asked for", made.Grams)
	}
	if !near(plan.Yield(), 39.31059555999909) {
		t.Errorf("Yield() = %v, want 39.31059555999909", plan.Yield())
	}
	if !near(plan.Consumed(), plan.Yield()) {
		t.Errorf("Consumed() = %v and Yield() = %v", plan.Consumed(), plan.Yield())
	}
	for _, one := range plan.Supplied {
		if !one.Excess {
			t.Errorf("%s is not in excess in a plan worked backwards", one.Formula)
		}
		if one.Moles != 0 || one.Grams != 0 {
			t.Errorf("%s was supplied after all: %+v", one.Formula, one)
		}
	}
	if len(plan.Leftover) != 0 {
		t.Errorf("Leftover = %+v, want nothing", plan.Leftover)
	}
	if ok, why := plan.Closes(); !ok {
		t.Errorf("Closes() = false: %s", why)
	}
}

func TestFromProductInMoles(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	plan, err := FromProduct(held, Amount{Formula: "Fe2O3", Moles: 2})
	if err != nil {
		t.Fatalf("FromProduct: %v", err)
	}
	if !near(plan.Extent, 1) {
		t.Errorf("Extent = %v, want 1: two moles of the oxide is one turn", plan.Extent)
	}
	made, _ := plan.Product("Fe2O3")
	if !near(made.Grams, 319.374) {
		t.Errorf("two moles of the oxide weighs %v g, want 319.374", made.Grams)
	}
}

func TestWeighAgainstTheTheoretical(t *testing.T) {
	held := mustBalance(t, "CuSO4·5H2O -> CuSO4 + 5H2O")
	plan, err := FromReactants(held, []Amount{{Formula: "CuSO9H10", Grams: 249.68}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if err := plan.Weigh(Amount{Formula: "CuSO4", Grams: 150}); err != nil {
		t.Fatalf("Weigh: %v", err)
	}
	if plan.Weighed != "CuSO4" || !near(plan.Actual, 150) {
		t.Fatalf("Weighed = %q at %v g", plan.Weighed, plan.Actual)
	}
	made, ok := plan.Product("CuSO4")
	if !ok {
		t.Fatalf("the plan makes no CuSO4")
	}
	if !near(plan.Percent, 100*150/made.Grams) {
		t.Errorf("Percent = %v, want %v", plan.Percent, 100*150/made.Grams)
	}
	if plan.Percent < 93 || plan.Percent > 95 {
		t.Errorf("Percent = %v, want a yield in the nineties", plan.Percent)
	}
	if !near(plan.theoretical(), made.Grams) {
		t.Errorf("theoretical() = %v, want %v", plan.theoretical(), made.Grams)
	}
}

func TestWeighRefuses(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	plan, err := FromReactants(held, []Amount{{Formula: "Fe", Grams: 100}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if err := plan.Weigh(Amount{Formula: "Fe", Grams: 10}); err == nil {
		t.Errorf("Weigh() took a reagent for a product")
	}
	if err := plan.Weigh(Amount{Formula: "H2O", Grams: 10}); err == nil {
		t.Errorf("Weigh() took a substance the equation does not make")
	}
	if err := plan.Weigh(Amount{Formula: "Xx", Grams: 10}); err == nil {
		t.Errorf("Weigh() took a formula that will not read")
	}
	if plan.Weighed != "" {
		t.Errorf("a refused weighing was recorded anyway: %q", plan.Weighed)
	}
}

func TestFromReactantsRefuses(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	cases := []struct {
		name    string
		amounts []Amount
		says    string
	}{
		{"nothing at all", nil, "so there is nothing to work from"},
		{"a product", []Amount{{Formula: "Fe2O3", Grams: 10}}, "is not a reagent of"},
		{"a stranger", []Amount{{Formula: "H2O", Grams: 10}}, "is not a substance of"},
		{"a bad formula", []Amount{{Formula: "Xx", Grams: 10}}, "not an element"},
		{"a negative amount", []Amount{{Formula: "Fe", Grams: -1}}, "is negative"},
		{"twice over", []Amount{{Formula: "Fe", Grams: 1, Moles: 1}}, "given twice over"},
		{"twice", []Amount{{Formula: "Fe", Grams: 1}, {Formula: "Fe", Grams: 2}}, "is given twice"},
	}
	for _, one := range cases {
		plan, err := FromReactants(held, one.amounts)
		if err == nil {
			t.Errorf("%s: FromReactants came back with an extent of %v and no error", one.name, plan.Extent)
			continue
		}
		if !strings.Contains(err.Error(), one.says) {
			t.Errorf("%s: FromReactants says %q, want it to mention %q", one.name, err, one.says)
		}
	}
	if _, err := FromReactants(nil, nil); err == nil {
		t.Errorf("FromReactants(nil, nil) came back without an error")
	}
}

func TestFromProductRefuses(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	cases := []struct {
		name string
		want Amount
		says string
	}{
		{"no amount", Amount{Formula: "Fe2O3"}, "no amount was given"},
		{"a reagent", Amount{Formula: "Fe", Grams: 10}, "is not a product of"},
		{"a stranger", Amount{Formula: "H2O", Grams: 10}, "is not a product of"},
		{"a bad formula", Amount{Formula: "Xx", Grams: 10}, "not an element"},
	}
	for _, one := range cases {
		plan, err := FromProduct(held, one.want)
		if err == nil {
			t.Errorf("%s: FromProduct came back with an extent of %v and no error", one.name, plan.Extent)
			continue
		}
		if !strings.Contains(err.Error(), one.says) {
			t.Errorf("%s: FromProduct says %q, want it to mention %q", one.name, err, one.says)
		}
	}
	if _, err := FromProduct(nil, Amount{Formula: "Fe2O3", Grams: 1}); err == nil {
		t.Errorf("FromProduct(nil, ...) came back without an error")
	}
}

func TestAmountGiven(t *testing.T) {
	if (Amount{}).Given() {
		t.Errorf("an empty amount says something")
	}
	if !(Amount{Grams: 1}).Given() {
		t.Errorf("a mass says something")
	}
	if !(Amount{Moles: 1}).Given() {
		t.Errorf("an amount in moles says something")
	}
}

func TestRenderAPlanWorkedForwards(t *testing.T) {
	held := mustBalance(t, "Al + Fe2O3 -> Al2O3 + Fe")
	plan, err := FromReactants(held, []Amount{
		{Formula: "Al", Grams: 27},
		{Formula: "Fe2O3", Grams: 500},
	})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if err := plan.Weigh(Amount{Formula: "Fe", Grams: 50}); err != nil {
		t.Fatalf("Weigh: %v", err)
	}
	text := plan.Render()
	for _, want := range []string{
		"2 Al + Fe2O3 -> Al2O3 + 2 Fe",
		"extent    0.500334",
		"limiting  Al",
		"limiting",
		"left      420.1032 g of Fe2O3",
		"totals    106.8968 g in and 106.8968 g out",
		"weighed   50.0000 g of Fe",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Render() leaves %q out:\n%s", want, text)
		}
	}
}

func TestRenderSaysWhenNothingIsLeft(t *testing.T) {
	held := mustBalance(t, "Fe + O2 -> Fe2O3")
	plan, err := FromReactants(held, []Amount{{Formula: "Fe", Grams: 100}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	text := plan.Render()
	if !strings.Contains(text, "every reagent is used up") {
		t.Errorf("Render() says nothing about the leftovers:\n%s", text)
	}
	if !strings.Contains(text, "in excess") {
		t.Errorf("Render() does not mark the oxygen as being there in plenty:\n%s", text)
	}
}
