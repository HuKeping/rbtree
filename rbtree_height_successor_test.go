// Copyright 2015, Hu Keping. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rbtree

import (
	"math"
	"math/rand"
	"testing"
)

// --- generic API ---

type hsInt int

func (a hsInt) Less(b hsInt) bool { return a < b }

func newHsTree(values ...int) *GenericRbtree[hsInt] {
	tree := NewGeneric[hsInt]()
	for _, v := range values {
		tree.Insert(hsInt(v))
	}
	return tree
}

func TestGenericHeight(t *testing.T) {
	cases := []struct {
		name   string
		values []int
		want   int
	}{
		{"empty", nil, 0},
		{"single node", []int{1}, 1},
		// A perfectly balanced 7-node tree has three levels.
		{"complete tree of 7", []int{4, 2, 6, 1, 3, 5, 7}, 3},
	}
	for _, c := range cases {
		if got := newHsTree(c.values...).Height(); got != c.want {
			t.Errorf("%s: Height() = %d, want %d", c.name, got, c.want)
		}
	}

	// Height must stay logarithmic after many inserts, otherwise the tree is not
	// balanced any more.
	tree := NewGeneric[hsInt]()
	const n = 1000
	for i := 0; i < n; i++ {
		tree.Insert(hsInt(i))
	}
	lower := int(math.Ceil(math.Log2(n + 1)))
	upper := 2 * lower
	if got := tree.Height(); got < lower || got > upper {
		t.Errorf("Height() = %d for %d keys, want between %d and %d", got, n, lower, upper)
	}

	// Height has to follow deletions too.
	for i := 0; i < n; i++ {
		tree.Delete(hsInt(i))
	}
	if got := tree.Height(); got != 0 {
		t.Errorf("Height() = %d after deleting everything, want 0", got)
	}
}

func TestGenericSuccessor(t *testing.T) {
	tree := newHsTree(10, 20, 30)

	cases := []struct {
		key      int
		wantVal  int
		wantFind bool
	}{
		{10, 20, true},
		{20, 30, true},
		{30, 0, false},  // nothing greater than the maximum
		{25, 30, true},  // key absent, next greater value is still reported
		{5, 10, true},   // key below the minimum
		{100, 0, false}, // key above the maximum
	}
	for _, c := range cases {
		got, ok := tree.Successor(hsInt(c.key))
		if ok != c.wantFind || (ok && int(got) != c.wantVal) {
			t.Errorf("Successor(%d) = %v, %v; want %v, %v", c.key, got, ok, c.wantVal, c.wantFind)
		}
	}

	if _, ok := NewGeneric[hsInt]().Successor(hsInt(1)); ok {
		t.Errorf("Successor on an empty tree should report false")
	}
}

func TestGenericSuccessorMatchesSortedOrder(t *testing.T) {
	random := rand.New(rand.NewSource(15))
	tree := NewGeneric[hsInt]()
	seen := map[int]struct{}{}
	for i := 0; i < 300; i++ {
		value := random.Intn(500)
		tree.Insert(hsInt(value))
		seen[value] = struct{}{}
	}

	ordered := make([]int, 0, len(seen))
	tree.ForEach(func(value hsInt) bool {
		ordered = append(ordered, int(value))
		return true
	})

	for i, value := range ordered {
		got, ok := tree.Successor(hsInt(value))
		if i == len(ordered)-1 {
			if ok {
				t.Fatalf("Successor(%d) = %v, want false for the maximum", value, got)
			}
			continue
		}
		if !ok || int(got) != ordered[i+1] {
			t.Fatalf("Successor(%d) = %v, %v; want %d", value, got, ok, ordered[i+1])
		}
	}
}

// --- legacy API ---

func TestLegacyHeight(t *testing.T) {
	tree := New()
	if got := tree.Height(); got != 0 {
		t.Errorf("Height() on an empty tree = %d, want 0", got)
	}

	tree.Insert(Int(1))
	if got := tree.Height(); got != 1 {
		t.Errorf("Height() with one node = %d, want 1", got)
	}

	balanced := New()
	for _, v := range []int{4, 2, 6, 1, 3, 5, 7} {
		balanced.Insert(Int(v))
	}
	if got := balanced.Height(); got != 3 {
		t.Errorf("Height() of a complete 7-node tree = %d, want 3", got)
	}
}

func TestLegacySuccessor(t *testing.T) {
	tree := New()
	for _, v := range []int{10, 20, 30} {
		tree.Insert(Int(v))
	}

	if got := tree.Successor(Int(10)); got != Int(20) {
		t.Errorf("Successor(10) = %v, want 20", got)
	}
	if got := tree.Successor(Int(25)); got != Int(30) {
		t.Errorf("Successor(25) = %v, want 30", got)
	}
	if got := tree.Successor(Int(5)); got != Int(10) {
		t.Errorf("Successor(5) = %v, want 10", got)
	}
	if got := tree.Successor(Int(30)); got != nil {
		t.Errorf("Successor(30) = %v, want nil", got)
	}
	if got := New().Successor(Int(1)); got != nil {
		t.Errorf("Successor on an empty tree = %v, want nil", got)
	}
	if got := tree.Successor(nil); got != nil {
		t.Errorf("Successor(nil) = %v, want nil", got)
	}
}

// Both APIs must report the same height and successor for the same input.
func TestLegacyAndGenericAgree(t *testing.T) {
	random := rand.New(rand.NewSource(2015))
	legacy := New()
	generic := NewGeneric[hsInt]()
	previous := 0

	for i := 0; i < 200; i++ {
		value := previous + random.Intn(5)
		previous = value
		legacy.Insert(Int(value))
		generic.Insert(hsInt(value))
	}

	if lh, gh := legacy.Height(), generic.Height(); lh != gh {
		t.Errorf("height mismatch: legacy %d, generic %d", lh, gh)
	}

	for value := 0; value <= previous+1; value++ {
		lv := legacy.Successor(Int(value))
		gv, gok := generic.Successor(hsInt(value))

		if (lv == nil) != !gok {
			t.Fatalf("successor presence mismatch at %d: legacy %v, generic %v/%v", value, lv, gv, gok)
		}
		if lv != nil && int(lv.(Int)) != int(gv) {
			t.Fatalf("successor mismatch at %d: legacy %v, generic %v", value, lv, gv)
		}
	}
}
