// Package element holds the elements a formula may be written out of.
//
// The weights are the conventional standard atomic weights: the mass of an average
// atom of the element as it occurs on Earth, in grams per mole. They are averages
// over the natural mixture of isotopes and they are not whole numbers, which is why
// chlorine is 35.45 rather than 35: about a quarter of the chlorine in the world is
// the heavier isotope.
//
// Symbols are case-significant and there is no way round it. Co is cobalt and CO is
// carbon monoxide; Cs is caesium and CS is a carbon-sulfur fragment. So a symbol is
// looked up exactly as it was written and a symbol that is not in the table is not in
// the table, which is a thing the caller has to be told rather than guessed at.
package element

import (
	"fmt"
	"sort"
	"strings"
)

// Element is one element of the table.
type Element struct {
	// Number is the atomic number.
	Number int
	Symbol string
	Name   string
	// Weight is the standard atomic weight in grams per mole.
	Weight float64
}

func (e Element) String() string {
	return fmt.Sprintf("%d %s %s, %.4f g/mol", e.Number, e.Symbol, e.Name, e.Weight)
}

// table is the elements this tool knows, in atomic number order.
var table = []Element{
	{1, "H", "hydrogen", 1.008},
	{2, "He", "helium", 4.0026},
	{3, "Li", "lithium", 6.94},
	{4, "Be", "beryllium", 9.0122},
	{5, "B", "boron", 10.81},
	{6, "C", "carbon", 12.011},
	{7, "N", "nitrogen", 14.007},
	{8, "O", "oxygen", 15.999},
	{9, "F", "fluorine", 18.998},
	{10, "Ne", "neon", 20.180},
	{11, "Na", "sodium", 22.990},
	{12, "Mg", "magnesium", 24.305},
	{13, "Al", "aluminium", 26.982},
	{14, "Si", "silicon", 28.085},
	{15, "P", "phosphorus", 30.974},
	{16, "S", "sulfur", 32.06},
	{17, "Cl", "chlorine", 35.45},
	{18, "Ar", "argon", 39.95},
	{19, "K", "potassium", 39.098},
	{20, "Ca", "calcium", 40.078},
	{22, "Ti", "titanium", 47.867},
	{23, "V", "vanadium", 50.942},
	{24, "Cr", "chromium", 51.996},
	{25, "Mn", "manganese", 54.938},
	{26, "Fe", "iron", 55.845},
	{27, "Co", "cobalt", 58.933},
	{28, "Ni", "nickel", 58.693},
	{29, "Cu", "copper", 63.546},
	{30, "Zn", "zinc", 65.38},
	{35, "Br", "bromine", 79.904},
	{47, "Ag", "silver", 107.87},
	{50, "Sn", "tin", 118.71},
	{53, "I", "iodine", 126.90},
	{56, "Ba", "barium", 137.33},
	{78, "Pt", "platinum", 195.08},
	{79, "Au", "gold", 196.97},
	{80, "Hg", "mercury", 200.59},
	{82, "Pb", "lead", 207.2},
	{83, "Bi", "bismuth", 208.98},
	{92, "U", "uranium", 238.03},
}

var bySymbol = func() map[string]*Element {
	out := make(map[string]*Element, len(table))
	for at := range table {
		out[table[at].Symbol] = &table[at]
	}
	return out
}()

// Of answers with the element of that symbol, or nil when the table has none. The
// symbol is taken exactly as it was written, because Co and CO are different things.
func Of(symbol string) *Element { return bySymbol[symbol] }

// Known reports whether the table holds a symbol.
func Known(symbol string) bool { return Of(symbol) != nil }

// Weight is the standard atomic weight of a symbol, and nought for a symbol the
// table does not hold. Callers that care about the difference ask Of.
func Weight(symbol string) float64 {
	if held := Of(symbol); held != nil {
		return held.Weight
	}
	return 0
}

// Count is how many elements the table holds.
func Count() int { return len(table) }

// All lists them in atomic number order, in the caller's own copy.
func All() []Element {
	out := make([]Element, len(table))
	copy(out, table)
	return out
}

// Symbols lists the symbols in atomic number order, in the caller's own copy.
func Symbols() []string {
	out := make([]string, 0, len(table))
	for _, held := range table {
		out = append(out, held.Symbol)
	}
	return out
}

// Longest is the length of the longest symbol in the table, which is how far a
// formula reader has to look ahead.
func Longest() int {
	most := 0
	for _, held := range table {
		if len(held.Symbol) > most {
			most = len(held.Symbol)
		}
	}
	return most
}

// Nearest lists the symbols that differ from the one given only in their case, which
// is the mistake worth pointing out when a symbol is not found.
func Nearest(symbol string) []string {
	folded := strings.ToLower(symbol)
	var out []string
	for _, held := range table {
		if strings.ToLower(held.Symbol) == folded && held.Symbol != symbol {
			out = append(out, held.Symbol)
		}
	}
	sort.Strings(out)
	return out
}

// Render prints the table.
func Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "elements  %d, the longest symbol %d letter(s)\n", Count(), Longest())
	fmt.Fprintf(&b, "  Z  sym  name           g/mol\n")
	for _, held := range table {
		fmt.Fprintf(&b, "%3d  %-3s  %-12s  %8.4f\n", held.Number, held.Symbol, held.Name, held.Weight)
	}
	return b.String()
}
