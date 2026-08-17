// Package stoich works out how much of everything a reaction consumes and makes.
//
// A balanced equation is a ratio, and a ratio on its own answers nothing. What it
// answers together with an amount is everything else: how far the reaction can go, which
// reagent runs out first, how much of each product comes off, and what is left in the
// flask afterwards.
//
// How far it can go is the extent: for every reagent whose amount is known, the moles
// available divided by the coefficient, and the smallest of those. The reagent that gave
// the smallest is the limiting one, and it is the one worth knowing, because putting
// more of anything else in changes nothing.
//
// The question is also asked backwards. Given a wanted amount of a product, how much of
// each reagent has to go in. There is no limiting reagent in that direction, because
// nothing has been put in yet: the extent comes from the target and the reagents follow
// from it.
package stoich

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"retort/internal/balance"
	"retort/internal/formula"
)

// parse reads a formula and answers with it flattened, which is the form substances are
// matched by: CuSO4 and Cu(SO4) and SO4Cu are the same reagent written three ways, and
// the first two flatten to the same thing.
func parse(text string) (string, error) {
	held, err := formula.Parse(text)
	if err != nil {
		return "", err
	}
	return held.Canonical(), nil
}

// Amount is how much of a substance there is, given either as a mass in grams or as an
// amount in moles.
type Amount struct {
	Formula string
	Grams   float64
	Moles   float64
}

// Given reports whether the amount says anything at all.
func (a Amount) Given() bool { return a.Grams > 0 || a.Moles > 0 }

// Charge is one reagent of a plan and what is known about it.
type Charge struct {
	// Coefficient is how many of this reagent one turn of the equation uses.
	Coefficient int64
	Formula     string
	// Mass is the molar mass in grams per mole.
	Mass float64
	// Moles and Grams are what was supplied, and Turns how many turns of the equation
	// that would run on its own.
	Moles float64
	Grams float64
	Turns float64
	// Excess says no amount was supplied for this reagent, so it is taken to be there
	// in plenty and cannot be the limiting one.
	Excess bool
}

// Made is one product of a plan and how much of it comes off.
type Made struct {
	Coefficient int64
	Formula     string
	Mass        float64
	Moles       float64
	Grams       float64
}

// Left is what is left of a reagent when the reaction has gone as far as it can.
type Left struct {
	Formula string
	Moles   float64
	Grams   float64
}

// Plan is the answer to how much of everything.
type Plan struct {
	Balanced *balance.Balanced

	// Supplied is one entry per reagent, in the order the equation writes them.
	Supplied []Charge
	// Limiting is the reagent that runs out first, and is nil for a plan worked
	// backwards from a wanted amount of a product, where nothing has been put in yet
	// and so nothing runs out.
	Limiting *Charge
	// Extent is how many turns of the equation the amounts allow.
	Extent float64

	Products []Made
	Leftover []Left

	// Backwards says the plan was worked from a wanted amount of a product, and Target
	// which product that was.
	Backwards bool
	Target    string

	// Actual and Percent are the mass that really came off and what fraction of the
	// theoretical yield that is, and mean nothing unless an actual mass was given.
	Actual  float64
	Percent float64
	Weighed string
}

// Made answers with what comes off of one product, and whether the equation makes it.
func (p *Plan) Product(flat string) (Made, bool) {
	for _, held := range p.Products {
		if held.Formula == flat {
			return held, true
		}
	}
	return Made{}, false
}

// Yield is the mass of everything the reaction makes.
func (p *Plan) Yield() float64 {
	total := 0.0
	for _, held := range p.Products {
		total += held.Grams
	}
	return total
}

// Consumed is the mass of everything the reaction uses up.
func (p *Plan) Consumed() float64 {
	total := 0.0
	for _, held := range p.Supplied {
		total += float64(held.Coefficient) * p.Extent * held.Mass
	}
	return total
}

// Closes reports whether the mass going in is the mass coming out, which it has to be,
// and says by how much it does not.
func (p *Plan) Closes() (bool, string) {
	in, out := p.Consumed(), p.Yield()
	if off := math.Abs(in - out); off > 1e-6*math.Max(1, in) {
		return false, fmt.Sprintf("%.6f g goes in and %.6f g comes out, which is %.6f g out",
			in, out, off)
	}
	return true, ""
}

// Render prints the plan.
func (p *Plan) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "plan      %s\n", p.Balanced.Equation())
	fmt.Fprintf(&b, "extent    %.6f turn(s) of the equation\n", p.Extent)
	if p.Limiting != nil {
		fmt.Fprintf(&b, "limiting  %s at %.4f g/mol, %.6f mol supplied against %d per turn\n",
			p.Limiting.Formula, p.Limiting.Mass, p.Limiting.Moles, p.Limiting.Coefficient)
	} else {
		fmt.Fprintf(&b, "limiting  none; the plan is worked backwards from %s\n", p.Target)
	}
	fmt.Fprintf(&b, "reagent        coeff       g/mol         mol           g  turns\n")
	for _, held := range p.Supplied {
		note := ""
		switch {
		case held.Excess:
			note = "in excess"
		case p.Limiting != nil && held.Formula == p.Limiting.Formula:
			note = "limiting"
		}
		fmt.Fprintf(&b, "%-14s %5d  %10.4f  %10.6f  %10.4f  %5.3f  %s\n",
			held.Formula, held.Coefficient, held.Mass, held.Moles, held.Grams, held.Turns, note)
	}
	fmt.Fprintf(&b, "product        coeff       g/mol         mol           g\n")
	for _, held := range p.Products {
		fmt.Fprintf(&b, "%-14s %5d  %10.4f  %10.6f  %10.4f\n",
			held.Formula, held.Coefficient, held.Mass, held.Moles, held.Grams)
	}
	if len(p.Leftover) > 0 {
		for _, held := range p.Leftover {
			fmt.Fprintf(&b, "left      %.4f g of %s, being %.6f mol\n", held.Grams, held.Formula, held.Moles)
		}
	} else if !p.Backwards {
		fmt.Fprintf(&b, "left      nothing; every reagent is used up\n")
	}
	fmt.Fprintf(&b, "totals    %.4f g in and %.4f g out\n", p.Consumed(), p.Yield())
	if p.Weighed != "" {
		fmt.Fprintf(&b, "weighed   %.4f g of %s against a theoretical %.4f g, a yield of %.2f%%\n",
			p.Actual, p.Weighed, p.theoretical(), p.Percent)
	}
	return b.String()
}

func (p *Plan) theoretical() float64 {
	if held, ok := p.Product(p.Weighed); ok {
		return held.Grams
	}
	return 0
}

// FromReactants works out a plan from the amounts of the reagents put in.
func FromReactants(b *balance.Balanced, amounts []Amount) (*Plan, error) {
	if b == nil {
		return nil, fmt.Errorf("there is no balanced equation to work from")
	}
	held, err := gather(b, amounts, false)
	if err != nil {
		return nil, err
	}
	out := &Plan{Balanced: b, Supplied: held}

	// The extent is as far as the reagent that runs out first allows.
	first := -1
	for at := range out.Supplied {
		one := &out.Supplied[at]
		if one.Excess {
			continue
		}
		if first < 0 || one.Turns < out.Supplied[first].Turns {
			first = at
		}
	}
	if first < 0 {
		return nil, fmt.Errorf("no amount was given for any reagent of %q, so there is nothing to work from",
			b.Equation())
	}
	out.Limiting = &out.Supplied[first]
	out.Extent = out.Supplied[first].Turns
	fill(out)
	return out, nil
}

// FromProduct works out a plan backwards from a wanted amount of a product.
func FromProduct(b *balance.Balanced, want Amount) (*Plan, error) {
	if b == nil {
		return nil, fmt.Errorf("there is no balanced equation to work from")
	}
	if !want.Given() {
		return nil, fmt.Errorf("no amount was given for %s", want.Formula)
	}
	flat, coefficient, mass, err := find(b, want.Formula, true)
	if err != nil {
		return nil, err
	}
	moles := want.Moles
	if moles == 0 {
		moles = want.Grams / mass
	}
	held, err := gather(b, nil, true)
	if err != nil {
		return nil, err
	}
	out := &Plan{
		Balanced:  b,
		Supplied:  held,
		Backwards: true,
		Target:    flat,
		Extent:    moles / float64(coefficient),
	}
	fill(out)
	return out, nil
}

// Weigh puts an actual mass of one product against the plan and works out the yield.
func (p *Plan) Weigh(actual Amount) error {
	flat, _, mass, err := find(p.Balanced, actual.Formula, true)
	if err != nil {
		return err
	}
	grams := actual.Grams
	if grams == 0 {
		grams = actual.Moles * mass
	}
	if grams < 0 {
		return fmt.Errorf("%.4f g of %s is not an amount", grams, flat)
	}
	held, ok := p.Product(flat)
	if !ok {
		return fmt.Errorf("%q does not make %s", p.Balanced.Equation(), flat)
	}
	p.Weighed = flat
	p.Actual = grams
	if held.Grams > 0 {
		p.Percent = 100 * grams / held.Grams
	}
	return nil
}

// gather builds one entry per reagent out of the amounts given.
func gather(b *balance.Balanced, amounts []Amount, backwards bool) ([]Charge, error) {
	species := b.Reaction.Species()
	byFlat := make(map[string]*Amount)
	for at := range amounts {
		flat, _, _, err := find(b, amounts[at].Formula, false)
		if err != nil {
			return nil, err
		}
		if amounts[at].Grams < 0 || amounts[at].Moles < 0 {
			return nil, fmt.Errorf("the amount of %s is negative", flat)
		}
		if amounts[at].Grams > 0 && amounts[at].Moles > 0 {
			return nil, fmt.Errorf("the amount of %s is given twice over, in grams and in moles", flat)
		}
		if other, ok := byFlat[flat]; ok {
			return nil, fmt.Errorf("the amount of %s is given twice, as %.4f g and as %.4f g",
				flat, other.Grams, amounts[at].Grams)
		}
		byFlat[flat] = &amounts[at]
	}
	out := make([]Charge, 0, b.Reaction.Lefts())
	for at := 0; at < b.Reaction.Lefts(); at++ {
		held := species[at]
		flat := held.Formula.Canonical()
		one := Charge{
			Coefficient: b.Coefficient(at),
			Formula:     flat,
			Mass:        held.Formula.Mass(),
			Excess:      true,
		}
		if given, ok := byFlat[flat]; ok && !backwards {
			one.Excess = false
			one.Moles = given.Moles
			if one.Moles == 0 {
				one.Moles = given.Grams / one.Mass
			}
			one.Grams = given.Grams
			if one.Grams == 0 {
				one.Grams = one.Moles * one.Mass
			}
			if one.Coefficient > 0 {
				one.Turns = one.Moles / float64(one.Coefficient)
			}
		}
		out = append(out, one)
	}
	if !backwards {
		for flat := range byFlat {
			found := false
			for _, one := range out {
				if one.Formula == flat {
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("%s is not a reagent of %q", flat, b.Equation())
			}
		}
	}
	return out, nil
}

// fill works the products and the leftovers out from the extent.
func fill(p *Plan) {
	species := p.Balanced.Reaction.Species()
	for at := p.Balanced.Reaction.Lefts(); at < len(species); at++ {
		held := species[at]
		made := Made{
			Coefficient: p.Balanced.Coefficient(at),
			Formula:     held.Formula.Canonical(),
			Mass:        held.Formula.Mass(),
		}
		made.Moles = float64(made.Coefficient) * p.Extent
		made.Grams = made.Moles * made.Mass
		p.Products = append(p.Products, made)
	}
	for at := range p.Supplied {
		one := &p.Supplied[at]
		if one.Excess {
			continue
		}
		spare := one.Moles - float64(one.Coefficient)*p.Extent
		if spare > 1e-12 {
			p.Leftover = append(p.Leftover, Left{
				Formula: one.Formula,
				Moles:   spare,
				Grams:   spare * one.Mass,
			})
		}
	}
	sort.SliceStable(p.Leftover, func(i, j int) bool { return p.Leftover[i].Grams > p.Leftover[j].Grams })
}

// find looks a substance up in the equation by its formula, on either side or on the
// right only, and answers with its flattened formula, its coefficient and its mass.
func find(b *balance.Balanced, text string, product bool) (string, int64, float64, error) {
	held, err := parse(text)
	if err != nil {
		return "", 0, 0, err
	}
	flat := held
	species := b.Reaction.Species()
	from := 0
	if product {
		from = b.Reaction.Lefts()
	}
	for at := from; at < len(species); at++ {
		if species[at].Formula.Canonical() == flat {
			return flat, b.Coefficient(at), species[at].Formula.Mass(), nil
		}
	}
	where := "a substance of"
	if product {
		where = "a product of"
	}
	return "", 0, 0, fmt.Errorf("%s is not %s %q", flat, where, b.Equation())
}
