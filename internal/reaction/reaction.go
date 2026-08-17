// Package reaction reads an equation and says what is on each side of it.
//
// An equation is two lists of substances with an arrow between them. The substances on
// a side are separated by a plus sign with a space on either side of it, and that is
// deliberate: a charge is written with a plus in it too, and Na^+ + Cl^- has to come
// apart in one place and not in three.
//
// A substance may be written with a coefficient in front of it. That coefficient is
// remembered and not obeyed: balancing works the coefficients out for itself and then
// says whether what it worked out agrees with what was written, which is the useful
// answer when somebody has written an equation down wrong.
//
// The same substance may be written more than once on a side. It happens when two
// equations are added together, and it means what it says: 2 H2 + 2 H2 is four moles of
// hydrogen, the same as 4 H2. So repeated substances on a side are gathered into one,
// because two columns of the same thing would leave the balance with a free choice
// between them and no reason to prefer either.
package reaction

import (
	"fmt"
	"strings"

	"retort/internal/formula"
)

// Arrows are the ways the two sides may be divided, longest first so that a long one is
// not mistaken for a short one inside it.
var Arrows = []string{"<=>", "-->", "->", "=>", "→", "⟶", "⇌", "="}

// MaxCoefficient is the largest coefficient this tool will read in front of a
// substance.
const MaxCoefficient = 1000

// Side says which side of the arrow a substance is on.
type Side int

// The two sides.
const (
	Left Side = iota
	Right
)

func (s Side) String() string {
	if s == Left {
		return "left"
	}
	return "right"
}

// Species is one substance on one side of an equation.
type Species struct {
	// Text is the substance as it was written, without its coefficient.
	Text    string
	Formula *formula.Formula
	Side    Side
	// Given is the coefficient written in front of it, and nought where none was.
	Given int
}

func (s Species) String() string {
	if s.Given > 1 {
		return fmt.Sprintf("%d %s", s.Given, s.Text)
	}
	return s.Text
}

// Reaction is a whole equation.
type Reaction struct {
	// Text is the equation as it was written and Arrow the arrow that was used.
	Text  string
	Arrow string

	species []Species
	lefts   int
}

// Len is how many substances the equation holds.
func (r *Reaction) Len() int { return len(r.species) }

// Species lists them, the left side first, in the caller's own copy.
func (r *Reaction) Species() []Species {
	out := make([]Species, len(r.species))
	copy(out, r.species)
	return out
}

// At is one substance, counted from nought over both sides.
func (r *Reaction) At(index int) Species { return r.species[index] }

// Reactants and Products are the two sides, in the caller's own copies.
func (r *Reaction) Reactants() []Species {
	out := make([]Species, r.lefts)
	copy(out, r.species[:r.lefts])
	return out
}

func (r *Reaction) Products() []Species {
	out := make([]Species, len(r.species)-r.lefts)
	copy(out, r.species[r.lefts:])
	return out
}

// Lefts is how many substances are on the left.
func (r *Reaction) Lefts() int { return r.lefts }

// Sign is plus one for a substance on the left and minus one for one on the right,
// which is how a substance goes into the matrix.
func (r *Reaction) Sign(index int) int64 {
	if index < r.lefts {
		return 1
	}
	return -1
}

// Elements lists every element on either side, in the order they were first written.
func (r *Reaction) Elements() []string {
	seen := make(map[string]bool)
	var out []string
	for _, held := range r.species {
		for _, one := range held.Formula.Elements() {
			if !seen[one.Symbol] {
				seen[one.Symbol] = true
				out = append(out, one.Symbol)
			}
		}
	}
	return out
}

// Ionic reports whether any substance in the equation carries a charge, which is when
// the charge has to balance as well as the elements.
func (r *Reaction) Ionic() bool {
	for _, held := range r.species {
		if held.Formula.Ionic() {
			return true
		}
	}
	return false
}

// Given reports whether every substance was written with a coefficient in front of it,
// which is when the equation can be checked against what was written.
func (r *Reaction) Given() bool {
	for _, held := range r.species {
		if held.Given == 0 {
			return false
		}
	}
	return true
}

// Render writes the equation out as it was read, with the coefficients that were
// written.
func (r *Reaction) Render() string {
	return r.render(func(at int) string { return r.species[at].String() })
}

// WithCoefficients writes the equation out with coefficients of the caller's choosing.
func (r *Reaction) WithCoefficients(held []int64) string {
	if len(held) != len(r.species) {
		return r.Render()
	}
	return r.render(func(at int) string {
		if held[at] == 1 {
			return r.species[at].Text
		}
		return fmt.Sprintf("%d %s", held[at], r.species[at].Text)
	})
}

func (r *Reaction) render(one func(int) string) string {
	left := make([]string, 0, r.lefts)
	for at := 0; at < r.lefts; at++ {
		left = append(left, one(at))
	}
	right := make([]string, 0, len(r.species)-r.lefts)
	for at := r.lefts; at < len(r.species); at++ {
		right = append(right, one(at))
	}
	arrow := r.Arrow
	if arrow == "" {
		arrow = "->"
	}
	return strings.Join(left, " + ") + " " + arrow + " " + strings.Join(right, " + ")
}

// Parse reads an equation.
func Parse(text string) (*Reaction, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("there is no equation to read")
	}
	arrow, at := findArrow(trimmed)
	if at < 0 {
		return nil, fmt.Errorf("%q has no arrow in it; the arrows are %s",
			text, strings.Join(Arrows, ", "))
	}
	if strings.Contains(trimmed[at+len(arrow):], arrow) {
		return nil, fmt.Errorf("%q has more than one arrow in it", text)
	}
	out := &Reaction{Text: trimmed, Arrow: arrow}
	left, err := readSide(text, trimmed[:at], Left)
	if err != nil {
		return nil, err
	}
	right, err := readSide(text, trimmed[at+len(arrow):], Right)
	if err != nil {
		return nil, err
	}
	out.species = append(out.species, left...)
	out.lefts = len(left)
	out.species = append(out.species, right...)
	if len(out.species) < 2 {
		return nil, fmt.Errorf("%q holds %d substance(s); an equation wants at least two",
			text, len(out.species))
	}
	return out, nil
}

// findArrow answers with the arrow the equation uses and where it is.
func findArrow(text string) (string, int) {
	best, where := "", -1
	for _, arrow := range Arrows {
		at := strings.Index(text, arrow)
		if at < 0 {
			continue
		}
		if where < 0 || at < where || (at == where && len(arrow) > len(best)) {
			best, where = arrow, at
		}
	}
	return best, where
}

// readSide reads one side of an equation and gathers the substances written twice.
func readSide(whole, text string, side Side) ([]Species, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("%q has nothing on its %s side", whole, side)
	}
	var out []Species
	for _, piece := range strings.Split(trimmed, " + ") {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			return nil, fmt.Errorf("%q has an empty substance on its %s side", whole, side)
		}
		given, body := coefficient(piece)
		if given > MaxCoefficient {
			return nil, fmt.Errorf("%q has a coefficient of %d in it, past the %d this tool reads",
				whole, given, MaxCoefficient)
		}
		if strings.TrimSpace(body) == "" {
			return nil, fmt.Errorf("%q has a coefficient with no substance after it on its %s side",
				whole, side)
		}
		held, err := formula.Parse(body)
		if err != nil {
			return nil, fmt.Errorf("%q on the %s of %q: %v", body, side, whole, err)
		}
		// The same substance written twice on a side is one substance in that much
		// quantity. Two columns of the same thing would leave the balance choosing
		// between them with nothing to choose on.
		if at := indexOf(out, held.Canonical()); at >= 0 {
			out[at].Given = add(out[at].Given, given)
			continue
		}
		out = append(out, Species{Text: held.Text, Formula: held, Side: side, Given: given})
	}
	return out, nil
}

// indexOf is where a substance already sits on this side, by its flattened formula, or
// minus one.
func indexOf(held []Species, flat string) int {
	for at := range held {
		if held[at].Formula.Canonical() == flat {
			return at
		}
	}
	return -1
}

// add puts two written coefficients together, counting an unwritten one as one.
func add(a, b int) int {
	if a == 0 {
		a = 1
	}
	if b == 0 {
		b = 1
	}
	return a + b
}

// coefficient takes a written coefficient off the front of a substance.
func coefficient(text string) (int, string) {
	at := 0
	for at < len(text) && text[at] >= '0' && text[at] <= '9' {
		at++
	}
	if at == 0 {
		return 0, text
	}
	rest := strings.TrimSpace(text[at:])
	// A leading number that is not followed by a substance is a count inside a formula
	// and not a coefficient, so it is left where it is.
	if rest == "" {
		return 0, text
	}
	held := 0
	for _, c := range text[:at] {
		held = held*10 + int(c-'0')
		if held > MaxCoefficient {
			break
		}
	}
	if held < 1 {
		return 0, text
	}
	return held, rest
}
