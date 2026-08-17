// Package catalogue holds the worked examples that ship inside the tool.
//
// They are here so that every route can be exercised and checked without anybody having
// to think of a reaction, and so that the awkward cases have a name: an equation that
// does not determine its own coefficients, an equation of ions where the charge has to
// balance too, an equation with the same substance written twice on a side.
package catalogue

import (
	"fmt"
	"sort"
	"strings"
)

// Entry is one worked example.
type Entry struct {
	Name     string
	About    string
	Equation string
	// Amounts are the reagents to work a plan from, in grams, and may be empty.
	Amounts map[string]float64
	// Target is a product to work a plan backwards from, and Wanted how much of it in
	// grams. Both are empty where the example goes forwards.
	Target string
	Wanted float64
	// Weighed is a product that was weighed and Actual how much of it came off, for
	// working out a percentage yield.
	Weighed string
	Actual  float64
	// Balances says the equation has exactly one balancing, which is what makes it a
	// worked example rather than a cautionary one.
	Balances bool
}

var shelf = map[string]*Entry{
	"rust": {
		Name:     "rust",
		About:    "iron burning in oxygen, a hundred grams of iron in plenty of air",
		Equation: "Fe + O2 -> Fe2O3",
		Amounts:  map[string]float64{"Fe": 100},
		Balances: true,
	},
	"thermite": {
		Name:     "thermite",
		About:    "aluminium taking the oxygen off iron oxide, with the aluminium short",
		Equation: "Al + Fe2O3 -> Al2O3 + Fe",
		Amounts:  map[string]float64{"Al": 27, "Fe2O3": 500},
		Balances: true,
	},
	"blue-vitriol": {
		Name:     "blue-vitriol",
		About:    "copper sulfate pentahydrate driven off to the anhydrous salt, with a mass weighed back",
		Equation: "CuSO4·5H2O -> CuSO4 + 5H2O",
		Amounts:  map[string]float64{"CuSO4·5H2O": 249.68},
		Weighed:  "CuSO4",
		Actual:   150,
		Balances: true,
	},
	"limewater": {
		Name:     "limewater",
		About:    "limestone dropped in acid, worked backwards from wanting ten grams of the gas",
		Equation: "CaCO3 + HCl -> CaCl2 + H2O + CO2",
		Target:   "CO2",
		Wanted:   10,
		Balances: true,
	},
	"permanganate": {
		Name:     "permanganate",
		About:    "permanganate oxidising iron in acid, an equation of ions where the charge balances too",
		Equation: "MnO4^- + Fe^2+ + H^+ -> Mn^2+ + Fe^3+ + H2O",
		Amounts:  map[string]float64{"MnO4^-": 11.894},
		Balances: true,
	},
	"burning-carbon": {
		Name:     "burning-carbon",
		About:    "carbon burning to a mixture of the two oxides, which no arithmetic can apportion",
		Equation: "C + O2 -> CO + CO2",
		Balances: false,
	},
	"twice-written": {
		Name:     "twice-written",
		About:    "hydrogen written twice on the left, which is what adding two equations together leaves",
		Equation: "H2 + H2 + O2 -> H2O",
		Amounts:  map[string]float64{"H2": 8},
		Balances: true,
	},
}

// Names lists the examples in name order.
func Names() []string {
	out := make([]string, 0, len(shelf))
	for name := range shelf {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Of answers with the example of that name, or nil when there is none. The name is read
// without regard to case or surrounding space.
func Of(name string) *Entry {
	return shelf[strings.ToLower(strings.TrimSpace(name))]
}

// Balancing lists the examples that have exactly one balancing, which are the ones a
// plan can be worked from.
func Balancing() []string {
	var out []string
	for _, name := range Names() {
		if shelf[name].Balances {
			out = append(out, name)
		}
	}
	return out
}

// Render prints the shelf.
func Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-14s %-46s %s\n", "example", "equation", "about")
	for _, name := range Names() {
		held := shelf[name]
		fmt.Fprintf(&b, "%-14s %-46s %s\n", held.Name, held.Equation, held.About)
	}
	return b.String()
}
