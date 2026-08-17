// Package balance works out the coefficients of an equation.
//
// One equation per element, one unknown per substance, everything equal to nought: the
// coefficients are the vectors the matrix of counts sends to nought, and there are as
// many independent ones as there are substances less the rank of the matrix. Which
// number that is decides what kind of answer there is to give.
//
// None means the equation cannot be balanced at all: something is on one side and not
// the other, or the counts simply do not admit it.
//
// One means there is exactly one set of coefficients up to a common factor, which is
// the ordinary case and the answer everybody wants.
//
// More than one means the equation does not determine its own coefficients. Carbon
// burning to a mixture of carbon monoxide and carbon dioxide is the standard example:
// every ratio of the two products balances, and picking one of them is a decision about
// the chemistry that the arithmetic has no way to make. Handing back one of infinitely
// many answers as though it were the answer is worse than refusing, because there is
// nothing in it to say that the others exist.
package balance

import (
	"fmt"
	"math/big"
	"strings"

	"retort/internal/element"
	"retort/internal/formula"
	"retort/internal/matrix"
	"retort/internal/reaction"
)

// ChargeRow is what the row that balances the charge is called in a printed matrix.
const ChargeRow = "charge"

// Balanced is a balanced equation.
type Balanced struct {
	Reaction *reaction.Reaction
	// Coefficients is one per substance, the left side first.
	Coefficients []int64
	// Elements are the rows of the matrix that was solved, charge last where the
	// equation is ionic.
	Elements []string
	Ionic    bool
	// Rank is the rank of the matrix and Freedom how many independent balancings there
	// are, which for an equation worth answering is one.
	Rank    int
	Freedom int

	built *matrix.Matrix
}

// Len is how many substances the equation holds.
func (b *Balanced) Len() int { return len(b.Coefficients) }

// Equation writes the balanced equation out.
func (b *Balanced) Equation() string { return b.Reaction.WithCoefficients(b.Coefficients) }

// Coefficient is the coefficient of one substance, counted from nought.
func (b *Balanced) Coefficient(at int) int64 { return b.Coefficients[at] }

// Matrix answers with the matrix that was solved, in the caller's own copy.
func (b *Balanced) Matrix() *matrix.Matrix { return b.built.Clone() }

// Labels are the names of the columns of the matrix, which are the substances.
func (b *Balanced) Labels() []string {
	out := make([]string, 0, b.Reaction.Len())
	for _, held := range b.Reaction.Species() {
		out = append(out, held.Formula.Canonical())
	}
	return out
}

// Agrees reports whether the coefficients worked out here are the ones the equation was
// written with, and says where they differ. It answers true where the equation was
// written without coefficients, because then there is nothing to disagree with.
func (b *Balanced) Agrees() (bool, string) {
	if !b.Reaction.Given() {
		return true, ""
	}
	for at, held := range b.Reaction.Species() {
		if int64(held.Given) != b.Coefficients[at] {
			return false, fmt.Sprintf("%s was written with %d in front of it and wants %d",
				held.Text, held.Given, b.Coefficients[at])
		}
	}
	return true, ""
}

// SideMass is what a turn of the equation weighs on each side. The two are the same
// number, because nothing is created or destroyed, and it is worth printing for that
// reason: a mass balance that does not close is a formula misread rather than a
// coefficient miscalculated.
func (b *Balanced) SideMass() (float64, float64) {
	left, right := 0.0, 0.0
	for at, held := range b.Reaction.Species() {
		mass := 0.0
		// Scale the counts of the substance by its coefficient to see what a turn of
		// the equation puts through it.
		scaled := held.Formula.Elements()
		for one := range scaled {
			scaled[one].N *= int(b.Coefficients[at])
		}
		for _, one := range scaled {
			mass += one.Mass()
		}
		if at < b.Reaction.Lefts() {
			left += mass
		} else {
			right += mass
		}
	}
	return left, right
}

// Check reports whether the coefficients really do balance the equation, element by
// element and then for charge, and says which element does not.
func (b *Balanced) Check() (bool, string) {
	for _, symbol := range b.Elements {
		if symbol == ChargeRow {
			continue
		}
		left, right := int64(0), int64(0)
		for at, held := range b.Reaction.Species() {
			got := int64(held.Formula.Count(symbol)) * b.Coefficients[at]
			if at < b.Reaction.Lefts() {
				left += got
			} else {
				right += got
			}
		}
		if left != right {
			name := symbol
			if known := element.Of(symbol); known != nil {
				name = known.Name
			}
			return false, fmt.Sprintf("%s: %d on the left and %d on the right", name, left, right)
		}
	}
	if b.Ionic {
		left, right := int64(0), int64(0)
		for at, held := range b.Reaction.Species() {
			got := int64(held.Formula.Charge()) * b.Coefficients[at]
			if at < b.Reaction.Lefts() {
				left += got
			} else {
				right += got
			}
		}
		if left != right {
			return false, fmt.Sprintf("charge: %+d on the left and %+d on the right", left, right)
		}
	}
	return true, ""
}

// Intact reports whether every substance of the equation is still the substance that
// was written. Nothing in a balancing changes a formula, so a formula that no longer
// reads as it was written has been worked on by something that was handed it, and every
// mass taken from it afterwards is wrong without saying so.
func (b *Balanced) Intact() (bool, string) {
	for _, held := range b.Reaction.Species() {
		again, err := formula.Parse(held.Text)
		if err != nil {
			return false, fmt.Sprintf("%s no longer reads as a formula: %v", held.Text, err)
		}
		if !formula.Same(again, held.Formula) {
			return false, fmt.Sprintf("%s was written as %s and now reads as %s",
				held.Text, again.Canonical(), held.Formula.Canonical())
		}
	}
	return true, ""
}

// Lowest reports whether the coefficients are the smallest whole numbers that balance
// the equation, which is what a chemist writes.
func (b *Balanced) Lowest() (bool, string) {
	divisor := new(big.Int)
	for _, held := range b.Coefficients {
		divisor.GCD(nil, nil, divisor, big.NewInt(abs(held)))
	}
	if divisor.Cmp(big.NewInt(1)) > 0 {
		return false, fmt.Sprintf("every coefficient divides by %s", divisor)
	}
	return true, ""
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// Render prints the balanced equation and how it was arrived at.
func (b *Balanced) Render() string {
	var s strings.Builder
	fmt.Fprintf(&s, "balanced  %s\n", b.Equation())
	fmt.Fprintf(&s, "written   %s\n", b.Reaction.Render())
	fmt.Fprintf(&s, "matrix    %d element(s) over %d substance(s), rank %d, %d independent balancing(s)\n",
		len(b.Elements), b.Len(), b.Rank, b.Freedom)
	left, right := b.SideMass()
	fmt.Fprintf(&s, "mass      %.4f g on the left and %.4f g on the right\n", left, right)
	if b.Ionic {
		fmt.Fprintf(&s, "ionic     the charge balances as well as the elements\n")
	}
	fmt.Fprintf(&s, "substance      coeff       g/mol\n")
	for at, held := range b.Reaction.Species() {
		fmt.Fprintf(&s, "%-14s %5d  %10.4f\n", held.Formula.Canonical(), b.Coefficients[at],
			held.Formula.Mass())
	}
	if ok, why := b.Agrees(); !ok {
		fmt.Fprintf(&s, "written   the equation as written does not balance: %s\n", why)
	}
	return s.String()
}

// Balance works the coefficients of an equation out.
func Balance(r *reaction.Reaction) (*Balanced, error) {
	if r == nil {
		return nil, fmt.Errorf("there is no equation to balance")
	}
	if r.Lefts() == 0 || r.Len()-r.Lefts() == 0 {
		return nil, fmt.Errorf("%q has nothing on one side of its arrow", r.Text)
	}
	rows := r.Elements()
	ionic := r.Ionic()
	if ionic {
		rows = append(rows, ChargeRow)
	}
	built := matrix.New(len(rows), r.Len())
	for row, symbol := range rows {
		for at, held := range r.Species() {
			count := int64(held.Formula.Count(symbol))
			if symbol == ChargeRow {
				count = int64(held.Formula.Charge())
			}
			built.AddInt(row, at, r.Sign(at)*count)
		}
	}

	out := &Balanced{
		Reaction: r,
		Elements: rows,
		Ionic:    ionic,
		built:    built,
		Rank:     built.Rank(),
	}
	space := built.Nullspace()
	out.Freedom = len(space)

	switch {
	case out.Freedom == 0:
		return nil, fmt.Errorf("%q cannot be balanced: %d element(s) over %d substance(s) leave nothing to solve for",
			r.Text, len(rows), r.Len())
	case out.Freedom > 1:
		return nil, fmt.Errorf("%q does not determine its own coefficients: %d substance(s) over a matrix of rank %d leave %d independent balancing(s), of which %s are two; say which of them is wanted by writing the ratio into the equation",
			r.Text, r.Len(), out.Rank, out.Freedom,
			strings.Join([]string{
				r.WithCoefficients(matrix.Integers(space[0])),
				r.WithCoefficients(matrix.Integers(space[1])),
			}, " and "))
	}

	out.Coefficients = matrix.Integers(space[0])
	for at, held := range out.Coefficients {
		if held <= 0 {
			return nil, fmt.Errorf("%q cannot be balanced with every coefficient positive: %s comes out at %d",
				r.Text, r.At(at).Text, held)
		}
	}
	return out, nil
}

// BalanceText reads an equation and balances it.
func BalanceText(text string) (*Balanced, error) {
	held, err := reaction.Parse(text)
	if err != nil {
		return nil, err
	}
	return Balance(held)
}
