// Copyright 2015, Hu Keping. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rbtree

import (
	"math/rand"
	"sort"
	"testing"
)

// deleteInt is a plain integer key with the Lessable contract.
type deleteInt int

func (a deleteInt) Less(b deleteInt) bool { return a < b }

func newDeleteTree(values ...int) *GenericRbtree[deleteInt] {
	tree := NewGeneric[deleteInt]()
	for _, v := range values {
		tree.Insert(deleteInt(v))
	}
	return tree
}

// checkInvariants walks the tree and fails on the first broken red-black rule:
// ordering, root colour, no red child under a red node, and equal black height.
func checkInvariants(t *testing.T, tree *GenericRbtree[deleteInt]) {
	t.Helper()

	var previous deleteInt
	visited := 0
	tree.ForEach(func(value deleteInt) bool {
		if visited > 0 && !previous.Less(value) {
			t.Fatalf("traversal out of order: %d then %d", previous, value)
		}
		previous = value
		visited++
		return true
	})
	if uint(visited) != tree.Len() {
		t.Fatalf("traversal visited %d values, Len reports %d", visited, tree.Len())
	}

	if tree.root != tree.nilNode && tree.root.color != BLACK {
		t.Fatalf("root must be black")
	}

	var blackHeight func(node *genericNode[deleteInt]) int
	blackHeight = func(node *genericNode[deleteInt]) int {
		if node == tree.nilNode {
			return 1
		}
		if node.color == RED && (node.left.color == RED || node.right.color == RED) {
			t.Fatalf("red node %d has a red child", node.value)
		}
		left := blackHeight(node.left)
		right := blackHeight(node.right)
		if left != right {
			t.Fatalf("black height differs below %d: %d vs %d", node.value, left, right)
		}
		if node.color == BLACK {
			return left + 1
		}
		return left
	}
	blackHeight(tree.root)
}

// remainingValues returns the tree contents in ascending order.
func remainingValues(tree *GenericRbtree[deleteInt]) []int {
	values := make([]int, 0, tree.Len())
	tree.ForEach(func(value deleteInt) bool {
		values = append(values, int(value))
		return true
	})
	return values
}

// Deleting a node with two children replaces it with its successor, which is
// the branch the previous tests never reached (successor had no coverage).
func TestGenericDeleteNodeWithTwoChildren(t *testing.T) {
	// 3 is the root and has two children; 1 has two children as well.
	tree := newDeleteTree(3, 1, 5, 0, 2, 4, 6)

	value, ok := tree.Delete(deleteInt(3))
	if !ok {
		t.Fatalf("deleting the root with two children should succeed")
	}
	if value != deleteInt(3) {
		t.Fatalf("Delete returned %d, want 3", value)
	}

	want := []int{0, 1, 2, 4, 5, 6}
	got := remainingValues(tree)
	if len(got) != len(want) {
		t.Fatalf("remaining values = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("remaining values = %v, want %v", got, want)
		}
	}
	checkInvariants(t, tree)
}

func TestGenericDeleteEveryNodeOneByOne(t *testing.T) {
	order := []int{7, 3, 18, 10, 22, 8, 11, 26, 2, 6, 13}
	for _, target := range order {
		tree := newDeleteTree(order...)
		if _, ok := tree.Delete(deleteInt(target)); !ok {
			t.Fatalf("Delete(%d) reported not found", target)
		}
		if tree.Contains(deleteInt(target)) {
			t.Fatalf("%d is still present after Delete", target)
		}
		if tree.Len() != uint(len(order)-1) {
			t.Fatalf("Len = %d, want %d", tree.Len(), len(order)-1)
		}
		checkInvariants(t, tree)
	}
}

func TestGenericDeleteFromEmptyTree(t *testing.T) {
	tree := NewGeneric[deleteInt]()

	if _, ok := tree.Delete(deleteInt(1)); ok {
		t.Fatalf("Delete on an empty tree should report not found")
	}
	if _, ok := tree.Min(); ok {
		t.Fatalf("Min on an empty tree should report not found")
	}
	if _, ok := tree.Max(); ok {
		t.Fatalf("Max on an empty tree should report not found")
	}
	checkInvariants(t, tree)
}

func TestGenericDeleteUntilEmpty(t *testing.T) {
	tree := newDeleteTree(5, 2, 8, 1, 3, 7, 9, 6)

	for tree.Len() > 0 {
		min, ok := tree.Min()
		if !ok {
			t.Fatalf("Min reported empty while Len = %d", tree.Len())
		}
		if _, ok := tree.Delete(min); !ok {
			t.Fatalf("Delete(min = %d) failed", min)
		}
		checkInvariants(t, tree)
	}
	if _, ok := tree.Get(deleteInt(5)); ok {
		t.Fatalf("tree should be empty")
	}
}

// Randomised operations keep the structural rules honest without hand-crafting
// every rotation case: after each batch the tree must still be a valid
// red-black tree holding exactly the reference set.
func TestGenericRandomizedInsertDelete(t *testing.T) {
	random := rand.New(rand.NewSource(20260503))
	tree := NewGeneric[deleteInt]()
	reference := map[int]struct{}{}

	for step := 0; step < 4000; step++ {
		key := random.Intn(400)
		if random.Intn(100) < 60 || len(reference) == 0 {
			tree.Insert(deleteInt(key))
			reference[key] = struct{}{}
		} else {
			_, deleted := tree.Delete(deleteInt(key))
			_, existed := reference[key]
			if deleted != existed {
				t.Fatalf("Delete(%d) ok = %v, key present = %v", key, deleted, existed)
			}
			delete(reference, key)
		}

		if step%97 == 0 {
			want := make([]int, 0, len(reference))
			for key := range reference {
				want = append(want, key)
			}
			sort.Ints(want)
			got := remainingValues(tree)
			if len(got) != len(want) {
				t.Fatalf("step %d: got %d values, want %d", step, len(got), len(want))
			}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("step %d: got %v, want %v", step, got, want)
				}
			}
			checkInvariants(t, tree)
		}
	}
}
