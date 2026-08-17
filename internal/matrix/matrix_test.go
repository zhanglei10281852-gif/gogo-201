package matrix

import (
	"math/big"
	"strings"
	"testing"
)

func rat(num, den int64) *big.Rat { return big.NewRat(num, den) }

func vector(pairs ...[2]int64) []*big.Rat {
	out := make([]*big.Rat, 0, len(pairs))
	for _, one := range pairs {
		out = append(out, rat(one[0], one[1]))
	}
	return out
}

func TestNewIsAllNought(t *testing.T) {
	held := New(2, 3)
	if held.Rows() != 2 || held.Cols() != 3 {
		t.Fatalf("New(2, 3) is %dx%d", held.Rows(), held.Cols())
	}
	for row := 0; row < 2; row++ {
		for col := 0; col < 3; col++ {
			if held.At(row, col).Sign() != 0 {
				t.Errorf("cell %d,%d is not nought", row, col)
			}
		}
	}
	if held.Rank() != 0 {
		t.Errorf("a matrix of nought has rank %d, want 0", held.Rank())
	}
}

func TestAtIsACopyAndOutOfRangeIsNought(t *testing.T) {
	held := New(1, 1)
	held.SetInt(0, 0, 5)
	got := held.At(0, 0)
	got.Add(got, rat(1, 1))
	if held.At(0, 0).RatString() != "5" {
		t.Fatalf("At() handed out the cell itself: it now reads %s", held.At(0, 0).RatString())
	}
	if held.At(9, 9).Sign() != 0 {
		t.Errorf("a cell off the end of the matrix is not nought")
	}
	held.SetInt(9, 9, 3)
	if held.At(0, 0).RatString() != "5" {
		t.Errorf("setting a cell off the end changed one inside")
	}
}

func TestAddIntGathers(t *testing.T) {
	held := New(1, 2)
	held.AddInt(0, 0, 2)
	held.AddInt(0, 0, 2)
	held.AddInt(0, 1, -3)
	if held.At(0, 0).RatString() != "4" {
		t.Errorf("two lots of two gathered to %s", held.At(0, 0).RatString())
	}
	if held.At(0, 1).RatString() != "-3" {
		t.Errorf("cell 0,1 reads %s, want -3", held.At(0, 1).RatString())
	}
}

func TestCloneIsIndependent(t *testing.T) {
	held := New(1, 2)
	held.SetInt(0, 0, 1)
	other := held.Clone()
	other.SetInt(0, 0, 9)
	if held.At(0, 0).RatString() != "1" {
		t.Fatalf("Clone() shares its cells with the matrix it came from")
	}
}

func TestReduceAndRank(t *testing.T) {
	held := New(2, 3)
	held.SetInt(0, 0, 2)
	held.SetInt(0, 1, 4)
	held.SetInt(0, 2, 2)
	held.SetInt(1, 0, 1)
	held.SetInt(1, 1, 2)
	held.SetInt(1, 2, 1)
	if got := held.Rank(); got != 1 {
		t.Fatalf("Rank() = %d, want 1 for two rows in the same ratio", got)
	}
	if held.At(0, 0).RatString() != "2" {
		t.Fatalf("Rank() reduced the matrix in place: cell 0,0 reads %s", held.At(0, 0).RatString())
	}
	pivots := held.Reduce()
	if len(pivots) != 1 || pivots[0] != 0 {
		t.Fatalf("Reduce() found pivots %v, want [0]", pivots)
	}
	if held.At(0, 0).RatString() != "1" || held.At(0, 1).RatString() != "2" {
		t.Fatalf("the reduced first row reads %s %s %s",
			held.At(0, 0).RatString(), held.At(0, 1).RatString(), held.At(0, 2).RatString())
	}
	for col := 0; col < 3; col++ {
		if held.At(1, col).Sign() != 0 {
			t.Errorf("the second row should have gone to nought, and %d reads %s",
				col, held.At(1, col).RatString())
		}
	}
}

// rust is the matrix of Fe + O2 -> Fe2O3, the left side positive and the right negative.
func rust() *Matrix {
	held := New(2, 3)
	held.AddInt(0, 0, 1)
	held.AddInt(0, 2, -2)
	held.AddInt(1, 1, 2)
	held.AddInt(1, 2, -3)
	return held
}

func TestNullspaceOfOneBalancing(t *testing.T) {
	held := rust()
	space := held.Nullspace()
	if len(space) != 1 {
		t.Fatalf("Nullspace() has %d vectors, want 1", len(space))
	}
	got := Integers(space[0])
	want := []int64{4, 3, 2}
	if len(got) != len(want) {
		t.Fatalf("Integers() = %v, want %v", got, want)
	}
	for at := range want {
		if got[at] != want[at] {
			t.Fatalf("Integers() = %v, want %v", got, want)
		}
	}
	if held.At(0, 0).RatString() != "1" {
		t.Errorf("Nullspace() reduced the matrix in place")
	}
}

func TestNullspaceOfMoreThanOneBalancing(t *testing.T) {
	// C + O2 -> CO + CO2, which every ratio of the two oxides balances.
	held := New(2, 4)
	held.AddInt(0, 0, 1)
	held.AddInt(0, 2, -1)
	held.AddInt(0, 3, -1)
	held.AddInt(1, 1, 2)
	held.AddInt(1, 2, -1)
	held.AddInt(1, 3, -2)
	if got := held.Rank(); got != 2 {
		t.Fatalf("Rank() = %d, want 2", got)
	}
	if got := len(held.Nullspace()); got != 2 {
		t.Fatalf("Nullspace() has %d vectors, want 2", got)
	}
}

func TestNullspaceOfNothingToSolveFor(t *testing.T) {
	held := New(1, 1)
	held.SetInt(0, 0, 1)
	if got := len(held.Nullspace()); got != 0 {
		t.Fatalf("Nullspace() has %d vectors, want none", got)
	}
}

func TestIntegersAreTheSmallestWholeOnes(t *testing.T) {
	cases := []struct {
		name string
		in   []*big.Rat
		want []int64
	}{
		{"halves and thirds", vector([2]int64{1, 2}, [2]int64{1, 3}), []int64{3, 2}},
		{"already whole", vector([2]int64{3, 1}, [2]int64{2, 1}), []int64{3, 2}},
		{"a multiple comes down", vector([2]int64{2, 1}, [2]int64{4, 1}, [2]int64{6, 1}), []int64{1, 2, 3}},
		{"eight six four", vector([2]int64{8, 1}, [2]int64{6, 1}, [2]int64{4, 1}), []int64{4, 3, 2}},
		{"the sign is turned round", vector([2]int64{-1, 1}, [2]int64{-2, 1}), []int64{1, 2}},
		{"nought stays nought", vector([2]int64{0, 1}, [2]int64{0, 1}), []int64{0, 0}},
		{"a nought in front", vector([2]int64{0, 1}, [2]int64{-4, 1}, [2]int64{2, 1}), []int64{0, 2, -1}},
		{"sevenths", vector([2]int64{4, 7}, [2]int64{6, 7}), []int64{2, 3}},
	}
	for _, one := range cases {
		got := Integers(one.in)
		if len(got) != len(one.want) {
			t.Errorf("%s: Integers() = %v, want %v", one.name, got, one.want)
			continue
		}
		for at := range one.want {
			if got[at] != one.want[at] {
				t.Errorf("%s: Integers() = %v, want %v", one.name, got, one.want)
				break
			}
		}
	}
	if got := Integers(nil); got != nil {
		t.Errorf("Integers(nil) = %v, want nil", got)
	}
}

func TestLeastCommon(t *testing.T) {
	cases := [][3]int64{
		{4, 6, 12},
		{3, 3, 3},
		{1, 7, 7},
		{0, 5, 1},
		{5, 0, 1},
	}
	for _, one := range cases {
		got := leastCommon(big.NewInt(one[0]), big.NewInt(one[1]))
		if got.Int64() != one[2] {
			t.Errorf("leastCommon(%d, %d) = %s, want %d", one[0], one[1], got, one[2])
		}
	}
}

func TestRender(t *testing.T) {
	held := rust()
	text := held.Render([]string{"Fe", "O2", "Fe2O3"})
	for _, want := range []string{"Fe", "O2", "Fe2O3", "-2", "-3"} {
		if !strings.Contains(text, want) {
			t.Errorf("Render() leaves %q out:\n%s", want, text)
		}
	}
	if lines := strings.Count(strings.TrimRight(text, "\n"), "\n"); lines != 2 {
		t.Errorf("Render() with labels has %d newlines inside it, want a heading and two rows", lines)
	}
	if strings.Contains(held.Render(nil), "Fe2O3") {
		t.Errorf("Render() without labels should print no heading")
	}
}
