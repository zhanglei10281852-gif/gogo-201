// Package matrix holds the small amount of exact linear algebra balancing an equation
// needs.
//
// Balancing a chemical equation is solving a set of simultaneous equations: one per
// element, one unknown per substance, all of them equal to nought. The answers are the
// coefficients, and they are whole numbers, so the arithmetic on the way to them has to
// be exact. Done in floating point, a coefficient that ought to be six comes out as
// 5.999999999999998 and has to be rounded, and the rounding is a guess. Done in exact
// fractions there is nothing to guess: the answer is a vector of rationals and the
// whole numbers fall out of it by multiplying up.
//
// Multiplying up is the last step and it has two halves. Clearing the denominators
// gives whole numbers, and dividing by their greatest common divisor gives the smallest
// whole numbers there are. A chemist writes the second: 4 Fe + 3 O2 makes 2 Fe2O3, not
// 8 Fe + 6 O2 making 4 Fe2O3. The two are the same reaction and only one of them is the
// equation.
package matrix

import (
	"fmt"
	"math/big"
	"strings"
)

// Matrix is a matrix of exact fractions.
type Matrix struct {
	rows  int
	cols  int
	cells []*big.Rat
}

// New makes a matrix of nought.
func New(rows, cols int) *Matrix {
	if rows < 0 || cols < 0 {
		return &Matrix{}
	}
	held := &Matrix{rows: rows, cols: cols, cells: make([]*big.Rat, rows*cols)}
	for at := range held.cells {
		held.cells[at] = new(big.Rat)
	}
	return held
}

// Rows and Cols are how big the matrix is.
func (m *Matrix) Rows() int { return m.rows }
func (m *Matrix) Cols() int { return m.cols }

// At is one cell.
func (m *Matrix) At(row, col int) *big.Rat {
	if row < 0 || row >= m.rows || col < 0 || col >= m.cols {
		return new(big.Rat)
	}
	return new(big.Rat).Set(m.cells[row*m.cols+col])
}

// Set puts a fraction in a cell.
func (m *Matrix) Set(row, col int, value *big.Rat) {
	if row < 0 || row >= m.rows || col < 0 || col >= m.cols {
		return
	}
	m.cells[row*m.cols+col] = new(big.Rat).Set(value)
}

// SetInt puts a whole number in a cell.
func (m *Matrix) SetInt(row, col int, value int64) {
	m.Set(row, col, new(big.Rat).SetInt64(value))
}

// AddInt adds a whole number to a cell, which is how the counts of an element are
// gathered when a substance turns up more than once.
func (m *Matrix) AddInt(row, col int, value int64) {
	held := m.At(row, col)
	m.Set(row, col, held.Add(held, new(big.Rat).SetInt64(value)))
}

// Clone answers with a matrix of the caller's own.
func (m *Matrix) Clone() *Matrix {
	out := New(m.rows, m.cols)
	for at, held := range m.cells {
		out.cells[at] = new(big.Rat).Set(held)
	}
	return out
}

// Reduce puts the matrix into reduced row echelon form and answers with the column
// each pivot fell in.
func (m *Matrix) Reduce() []int {
	var pivots []int
	row := 0
	for col := 0; col < m.cols && row < m.rows; col++ {
		// Find a row at or below this one with something in this column.
		found := -1
		for held := row; held < m.rows; held++ {
			if m.cells[held*m.cols+col].Sign() != 0 {
				found = held
				break
			}
		}
		if found < 0 {
			continue
		}
		m.swapRows(row, found)
		m.scaleRow(row, new(big.Rat).Inv(m.cells[row*m.cols+col]))
		for held := 0; held < m.rows; held++ {
			if held == row {
				continue
			}
			factor := m.cells[held*m.cols+col]
			if factor.Sign() == 0 {
				continue
			}
			m.addRow(held, row, new(big.Rat).Neg(factor))
		}
		pivots = append(pivots, col)
		row++
	}
	return pivots
}

func (m *Matrix) swapRows(a, b int) {
	if a == b {
		return
	}
	for col := 0; col < m.cols; col++ {
		m.cells[a*m.cols+col], m.cells[b*m.cols+col] = m.cells[b*m.cols+col], m.cells[a*m.cols+col]
	}
}

func (m *Matrix) scaleRow(row int, by *big.Rat) {
	for col := 0; col < m.cols; col++ {
		held := m.cells[row*m.cols+col]
		m.cells[row*m.cols+col] = new(big.Rat).Mul(held, by)
	}
}

// addRow adds so much of one row to another.
func (m *Matrix) addRow(into, from int, by *big.Rat) {
	for col := 0; col < m.cols; col++ {
		held := new(big.Rat).Mul(m.cells[from*m.cols+col], by)
		m.cells[into*m.cols+col] = held.Add(held, m.cells[into*m.cols+col])
	}
}

// Rank is how many independent rows the matrix has.
func (m *Matrix) Rank() int { return len(m.Clone().Reduce()) }

// Nullspace answers with a basis for the vectors the matrix sends to nought, one
// vector per column the reduction found no pivot in. The matrix itself is left alone.
func (m *Matrix) Nullspace() [][]*big.Rat {
	held := m.Clone()
	pivots := held.Reduce()
	pivotOf := make(map[int]int, len(pivots))
	for row, col := range pivots {
		pivotOf[col] = row
	}
	var out [][]*big.Rat
	for col := 0; col < m.cols; col++ {
		if _, ok := pivotOf[col]; ok {
			continue
		}
		// One free column, one basis vector: a one in the free column, and minus the
		// column's entry in each pivot row.
		vector := make([]*big.Rat, m.cols)
		for at := range vector {
			vector[at] = new(big.Rat)
		}
		vector[col] = new(big.Rat).SetInt64(1)
		for row, at := range pivots {
			vector[at] = new(big.Rat).Neg(held.At(row, col))
		}
		out = append(out, vector)
	}
	return out
}

// Integers turns a vector of fractions into the smallest whole numbers in the same
// ratio, with the first one that is not nought made positive.
//
// Clearing the denominators is the first half and reducing by the greatest common
// divisor is the second. Without the second the answer is a whole-number multiple of
// the equation rather than the equation.
func Integers(vector []*big.Rat) []int64 {
	if len(vector) == 0 {
		return nil
	}
	// Multiply up by the least common multiple of the denominators.
	lcm := big.NewInt(1)
	for _, held := range vector {
		lcm = leastCommon(lcm, held.Denom())
	}
	whole := make([]*big.Int, len(vector))
	for at, held := range vector {
		scaled := new(big.Rat).Mul(held, new(big.Rat).SetInt(lcm))
		whole[at] = new(big.Int).Set(scaled.Num())
	}
	// And come down again by the greatest common divisor, which is what makes these
	// the smallest whole numbers in the ratio rather than some multiple of them.
	divisor := new(big.Int)
	for _, held := range whole {
		divisor.GCD(nil, nil, divisor, new(big.Int).Abs(held))
	}
	if divisor.Sign() > 0 {
		for at := range whole {
			whole[at].Quo(whole[at], divisor)
		}
	}
	// The sign of a basis vector is arbitrary, so the first coefficient that is not
	// nought is made positive.
	for _, held := range whole {
		if held.Sign() < 0 {
			for at := range whole {
				whole[at].Neg(whole[at])
			}
			break
		}
		if held.Sign() > 0 {
			break
		}
	}
	out := make([]int64, len(whole))
	for at, held := range whole {
		out[at] = held.Int64()
	}
	return out
}

// leastCommon is the least common multiple of two whole numbers.
func leastCommon(a, b *big.Int) *big.Int {
	if a.Sign() == 0 || b.Sign() == 0 {
		return big.NewInt(1)
	}
	divisor := new(big.Int).GCD(nil, nil, new(big.Int).Abs(a), new(big.Int).Abs(b))
	out := new(big.Int).Mul(new(big.Int).Abs(a), new(big.Int).Abs(b))
	return out.Quo(out, divisor)
}

// Render prints the matrix, which is what a report of a balancing shows.
func (m *Matrix) Render(labels []string) string {
	var b strings.Builder
	if len(labels) == m.cols {
		fmt.Fprintf(&b, "      ")
		for _, held := range labels {
			fmt.Fprintf(&b, "%8s", held)
		}
		fmt.Fprintf(&b, "\n")
	}
	for row := 0; row < m.rows; row++ {
		fmt.Fprintf(&b, "%6s", "")
		for col := 0; col < m.cols; col++ {
			fmt.Fprintf(&b, "%8s", m.At(row, col).RatString())
		}
		fmt.Fprintf(&b, "\n")
	}
	return b.String()
}
