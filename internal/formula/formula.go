// Package formula reads a chemical formula and says what it is made of.
//
// A formula is written the way a chemist writes it: symbols with counts after them,
// groups in brackets with counts after those, waters of crystallisation after a raised
// dot, and a charge at the end after a caret. Fe2(SO4)3 is two irons, three sulfurs
// and twelve oxygens. CuSO4·5H2O is that plus ten more hydrogens and five more
// oxygens, and the five multiplies the whole of the water and not just its hydrogen.
// SO4^2- carries two negative charges.
//
// The elements of a formula are kept in the order they were written, because that
// order is how the formula reads and how it is printed back. Sulfuric acid is H2SO4
// and not H2O4S, and a formula that comes back with its elements in some other order
// is a different piece of writing even where it is the same substance.
package formula

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"retort/internal/element"
)

// Dots are the characters a water of crystallisation may be written after.
const Dots = "·*.•"

// MaxCount is the largest count this tool will read after a symbol or a group.
const MaxCount = 1000

// Count is one element of a formula and how many of it there are.
type Count struct {
	Symbol string
	N      int
}

func (c Count) String() string {
	if c.N == 1 {
		return c.Symbol
	}
	return fmt.Sprintf("%s%d", c.Symbol, c.N)
}

// Mass is what this many of the element weigh, in grams per mole.
func (c Count) Mass() float64 { return float64(c.N) * element.Weight(c.Symbol) }

// Formula is a formula as it was read.
type Formula struct {
	// Text is the formula as it was written.
	Text string

	counts []Count
	charge int
}

// Len is how many different elements the formula holds.
func (f *Formula) Len() int { return len(f.counts) }

// Elements lists them in the order they were written, in the caller's own copy. It is
// a copy because whoever works out a balance multiplies the counts of a formula by a
// coefficient to check its own answer, and none of that may reach the formula: the
// formula is what the chemist wrote.
func (f *Formula) Elements() []Count {
	out := make([]Count, len(f.counts))
	copy(out, f.counts)
	return out
}

// Sorted lists them in symbol order, in the caller's own copy.
func (f *Formula) Sorted() []Count {
	out := f.Elements()
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}

// Count is how many of one element the formula holds, and nought for an element it
// does not hold.
func (f *Formula) Count(symbol string) int {
	for _, held := range f.counts {
		if held.Symbol == symbol {
			return held.N
		}
	}
	return 0
}

// Holds reports whether the formula holds an element at all.
func (f *Formula) Holds(symbol string) bool {
	for _, held := range f.counts {
		if held.Symbol == symbol {
			return true
		}
	}
	return false
}

// Atoms is how many atoms the formula has in it altogether.
func (f *Formula) Atoms() int {
	n := 0
	for _, held := range f.counts {
		n += held.N
	}
	return n
}

// Charge is the charge the formula carries, in units of the elementary charge.
func (f *Formula) Charge() int { return f.charge }

// Ionic reports whether the formula carries a charge.
func (f *Formula) Ionic() bool { return f.charge != 0 }

// Mass is the molar mass in grams per mole.
func (f *Formula) Mass() float64 {
	total := 0.0
	for _, held := range f.counts {
		total += held.Mass()
	}
	return total
}

// Canonical writes the formula out with its elements collapsed, in the order they were
// written. Fe2(SO4)3 comes back as Fe2S3O12, which is the same substance written flat.
func (f *Formula) Canonical() string {
	var b strings.Builder
	for _, held := range f.counts {
		b.WriteString(held.String())
	}
	b.WriteString(chargeText(f.charge))
	return b.String()
}

func chargeText(charge int) string {
	switch {
	case charge == 0:
		return ""
	case charge == 1:
		return "^+"
	case charge == -1:
		return "^-"
	case charge > 0:
		return fmt.Sprintf("^%d+", charge)
	default:
		return fmt.Sprintf("^%d-", -charge)
	}
}

// Share is how much of the mass of a formula one element accounts for.
type Share struct {
	Symbol string
	N      int
	Mass   float64
	// Percent is the share of the whole mass, out of a hundred.
	Percent float64
}

// Composition is what fraction of the mass each element accounts for, in the order
// the elements were written.
func (f *Formula) Composition() []Share {
	whole := f.Mass()
	out := make([]Share, 0, len(f.counts))
	for _, held := range f.counts {
		share := Share{Symbol: held.Symbol, N: held.N, Mass: held.Mass()}
		if whole > 0 {
			share.Percent = 100 * share.Mass / whole
		}
		out = append(out, share)
	}
	return out
}

// Render prints what the formula is made of.
func (f *Formula) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "formula   %s\n", f.Text)
	fmt.Fprintf(&b, "flat      %s\n", f.Canonical())
	fmt.Fprintf(&b, "mass      %.4f g/mol over %d atom(s) of %d element(s)\n",
		f.Mass(), f.Atoms(), f.Len())
	if f.Ionic() {
		fmt.Fprintf(&b, "charge    %+d\n", f.charge)
	}
	fmt.Fprintf(&b, "element  count       g/mol   per cent\n")
	for _, held := range f.Composition() {
		fmt.Fprintf(&b, "%-7s  %5d  %10.4f  %8.3f\n", held.Symbol, held.N, held.Mass, held.Percent)
	}
	return b.String()
}

// Same reports whether two formulas are made of the same elements in the same counts,
// in the same order, and carry the same charge.
func Same(a, b *Formula) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.charge != b.charge || len(a.counts) != len(b.counts) {
		return false
	}
	for at := range a.counts {
		if a.counts[at] != b.counts[at] {
			return false
		}
	}
	return true
}

// Parse reads a formula.
func Parse(text string) (*Formula, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("there is no formula to read")
	}
	body, charge, err := splitCharge(trimmed)
	if err != nil {
		return nil, err
	}
	gathered := newTally()
	for at, piece := range splitDots(body) {
		multiplier := 1
		rest := piece
		if at > 0 {
			// A water of crystallisation may be written with a count in front of it,
			// and that count multiplies the whole of what follows the dot.
			if held, tail, ok := leadingNumber(piece); ok {
				multiplier, rest = held, tail
			}
		}
		if strings.TrimSpace(rest) == "" {
			return nil, fmt.Errorf("%q has nothing after one of its dots", text)
		}
		if err := readPart(gathered, trimmed, rest, multiplier); err != nil {
			return nil, err
		}
	}
	if len(gathered.order) == 0 {
		return nil, fmt.Errorf("%q holds no element", text)
	}
	return &Formula{Text: trimmed, counts: gathered.counts(), charge: charge}, nil
}

// MustParse reads a formula and gives up if it will not read, which is for the tables
// this tool ships with.
func MustParse(text string) *Formula {
	held, err := Parse(text)
	if err != nil {
		panic(err)
	}
	return held
}

// splitCharge takes the charge off the end of a formula.
func splitCharge(text string) (string, int, error) {
	at := strings.Index(text, "^")
	if at < 0 {
		return text, 0, nil
	}
	body, tail := text[:at], text[at+1:]
	if body == "" {
		return "", 0, fmt.Errorf("%q is a charge with no formula in front of it", text)
	}
	if tail == "" {
		return "", 0, fmt.Errorf("%q ends with a caret and no charge after it", text)
	}
	sign := 0
	digits := tail
	switch {
	case strings.HasSuffix(tail, "+"):
		sign, digits = 1, tail[:len(tail)-1]
	case strings.HasSuffix(tail, "-"):
		sign, digits = -1, tail[:len(tail)-1]
	case strings.HasPrefix(tail, "+"):
		sign, digits = 1, tail[1:]
	case strings.HasPrefix(tail, "-"):
		sign, digits = -1, tail[1:]
	default:
		return "", 0, fmt.Errorf("the charge on %q reads %q and it wants a plus or a minus on it",
			text, tail)
	}
	size := 1
	if digits != "" {
		held, err := strconv.Atoi(digits)
		if err != nil {
			return "", 0, fmt.Errorf("the charge on %q reads %q, which is not a number", text, tail)
		}
		if held < 1 || held > 12 {
			return "", 0, fmt.Errorf("the charge on %q is %d, and this tool reads 1 to 12", text, held)
		}
		size = held
	}
	return body, sign * size, nil
}

// splitDots breaks a formula at its raised dots, which is where the waters of
// crystallisation are written.
func splitDots(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return strings.ContainsRune(Dots, r)
	})
}

// leadingNumber takes a whole number off the front of a piece of formula.
func leadingNumber(text string) (int, string, bool) {
	at := 0
	for at < len(text) && text[at] >= '0' && text[at] <= '9' {
		at++
	}
	if at == 0 {
		return 0, text, false
	}
	held, err := strconv.Atoi(text[:at])
	if err != nil || held < 1 {
		return 0, text, false
	}
	return held, text[at:], true
}

// tally gathers the elements of a formula in the order they are first met.
type tally struct {
	order []string
	held  map[string]int
}

func newTally() *tally { return &tally{held: make(map[string]int)} }

func (t *tally) add(symbol string, n int) {
	if _, ok := t.held[symbol]; !ok {
		t.order = append(t.order, symbol)
	}
	t.held[symbol] += n
}

func (t *tally) counts() []Count {
	out := make([]Count, 0, len(t.order))
	for _, symbol := range t.order {
		out = append(out, Count{Symbol: symbol, N: t.held[symbol]})
	}
	return out
}

// readPart reads one piece of a formula, which is a run of symbols and bracketed
// groups, and adds what it finds to the tally so many times over.
func readPart(into *tally, whole, text string, multiplier int) error {
	at := 0
	for at < len(text) {
		switch c := text[at]; {
		case c == '(' || c == '[':
			end, err := matching(whole, text, at)
			if err != nil {
				return err
			}
			inside := text[at+1 : end]
			if strings.TrimSpace(inside) == "" {
				return fmt.Errorf("%q has an empty group in it", whole)
			}
			count, next, err := readCount(whole, text, end+1)
			if err != nil {
				return err
			}
			if err := readPart(into, whole, inside, multiplier*count); err != nil {
				return err
			}
			at = next
		case c >= 'A' && c <= 'Z':
			symbol, next := readSymbol(text, at)
			if !element.Known(symbol) {
				if near := element.Nearest(symbol); len(near) > 0 {
					return fmt.Errorf("%q has no element %s in it; did you mean %s",
						whole, symbol, strings.Join(near, " or "))
				}
				return fmt.Errorf("%q names %s, which is not an element this tool knows",
					whole, symbol)
			}
			count, after, err := readCount(whole, text, next)
			if err != nil {
				return err
			}
			into.add(symbol, multiplier*count)
			at = after
		case c == ' ':
			at++
		default:
			return fmt.Errorf("%q has a %q in it where an element or a bracket should be",
				whole, string(c))
		}
	}
	return nil
}

// readSymbol takes one element symbol off the front, longest first, so that Cl is
// read as chlorine rather than as carbon followed by something.
func readSymbol(text string, at int) (string, int) {
	longest := element.Longest()
	for size := longest; size > 1; size-- {
		if at+size <= len(text) && element.Known(text[at:at+size]) {
			return text[at : at+size], at + size
		}
	}
	return text[at : at+1], at + 1
}

// readCount takes the number after a symbol or a group off the front, and answers with
// one where there is no number.
func readCount(whole, text string, at int) (int, int, error) {
	start := at
	for at < len(text) && text[at] >= '0' && text[at] <= '9' {
		at++
	}
	if at == start {
		return 1, at, nil
	}
	held, err := strconv.Atoi(text[start:at])
	if err != nil {
		return 0, 0, fmt.Errorf("%q has %q in it where a count should be", whole, text[start:at])
	}
	if held < 1 {
		return 0, 0, fmt.Errorf("%q has a count of %d in it", whole, held)
	}
	if held > MaxCount {
		return 0, 0, fmt.Errorf("%q has a count of %d in it, past the %d this tool reads",
			whole, held, MaxCount)
	}
	return held, at, nil
}

// matching finds the bracket that closes the one at the position given.
func matching(whole, text string, at int) (int, error) {
	open, shut := text[at], byte(')')
	if open == '[' {
		shut = ']'
	}
	depth := 0
	for held := at; held < len(text); held++ {
		switch text[held] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
			if depth == 0 {
				if text[held] != shut {
					return 0, fmt.Errorf("%q opens a group with %q and closes it with %q",
						whole, string(open), string(text[held]))
				}
				return held, nil
			}
		}
	}
	return 0, fmt.Errorf("%q opens a group and never closes it", whole)
}
