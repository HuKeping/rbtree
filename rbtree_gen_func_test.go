// Copyright 2015, Hu Keping. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rbtree

import (
	"sort"
	"testing"
)

type orderedByAge struct {
	Name string
	Age  int
}

func TestNewFuncAcceptsPlainBuiltinTypes(t *testing.T) {
	tree := NewFunc(func(a, b int) bool { return a < b })

	for _, value := range []int{5, 3, 9, 1, 7} {
		tree.Insert(value)
	}

	want := []int{1, 3, 5, 7, 9}
	got := make([]int, 0, tree.Len())
	tree.ForEach(func(value int) bool {
		got = append(got, value)
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("traversal = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("traversal = %v, want %v", got, want)
		}
	}

	if value, ok := tree.Get(7); !ok || value != 7 {
		t.Fatalf("Get(7) = %v, %v", value, ok)
	}
	if _, ok := tree.Get(4); ok {
		t.Fatalf("Get(4) should report not found")
	}
}

// Structs do not need a wrapper type or a Less method: the ordering can be a
// field-specific comparison, and one type can be stored under several orders.
func TestNewFuncOrdersStructsByFieldWithoutWrapperType(t *testing.T) {
	byAge := NewFunc(func(a, b orderedByAge) bool { return a.Age < b.Age })
	for _, person := range []orderedByAge{{"amy", 31}, {"bob", 25}, {"cid", 40}} {
		byAge.Insert(person)
	}

	ages := make([]int, 0, byAge.Len())
	byAge.ForEach(func(person orderedByAge) bool {
		ages = append(ages, person.Age)
		return true
	})
	if len(ages) != 3 || ages[0] != 25 || ages[1] != 31 || ages[2] != 40 {
		t.Fatalf("ages in tree order = %v, want [25 31 40]", ages)
	}

	// The same values under a different comparator form a different tree.
	byName := NewFunc(func(a, b orderedByAge) bool { return a.Name < b.Name })
	for _, person := range []orderedByAge{{"amy", 31}, {"bob", 25}, {"cid", 40}} {
		byName.Insert(person)
	}
	names := make([]string, 0, byName.Len())
	byName.ForEach(func(person orderedByAge) bool {
		names = append(names, person.Name)
		return true
	})
	if len(names) != 3 || names[0] != "amy" || names[1] != "bob" || names[2] != "cid" {
		t.Fatalf("names in tree order = %v, want [amy bob cid]", names)
	}
}

func TestNewFuncKeepsSingleEntryPerKey(t *testing.T) {
	tree := NewFunc(func(a, b int) bool { return a < b })

	tree.Insert(2)
	tree.Insert(2)
	tree.Insert(2)

	if tree.Len() != 1 {
		t.Fatalf("Len = %d, want 1", tree.Len())
	}
	if value, ok := tree.Delete(2); !ok || value != 2 {
		t.Fatalf("Delete(2) = %v, %v", value, ok)
	}
	if tree.Len() != 0 {
		t.Fatalf("Len = %d after delete, want 0", tree.Len())
	}
}

func TestNewFuncDeleteReturnsTheRequestedKey(t *testing.T) {
	tree := NewFunc(func(a, b orderedByAge) bool { return a.Age < b.Age })
	for _, person := range []orderedByAge{{"amy", 31}, {"bob", 25}, {"cid", 40}} {
		tree.Insert(person)
	}

	// "bob" has the middle age, so removing it hits the two-children path.
	value, ok := tree.Delete(orderedByAge{Age: 25})
	if !ok {
		t.Fatalf("Delete(bob) reported not found")
	}
	if value.Name != "bob" {
		t.Fatalf("Delete returned %q, want the requested key bob", value.Name)
	}
}

func TestNewFuncRejectsNilComparator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatalf("NewFunc(nil) should panic")
		}
	}()

	NewFunc[int](nil)
}

func TestNewFuncMatchesSliceOrdering(t *testing.T) {
	tree := NewFunc(func(a, b int) bool { return a > b }) // 降序
	values := []int{4, 1, 7, 2, 8, 2, 5}

	seen := map[int]struct{}{}
	for _, value := range values {
		tree.Insert(value)
		seen[value] = struct{}{}
	}

	want := make([]int, 0, len(seen))
	for value := range seen {
		want = append(want, value)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(want)))

	got := make([]int, 0, tree.Len())
	tree.ForEach(func(value int) bool {
		got = append(got, value)
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("traversal = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("traversal = %v, want %v", got, want)
		}
	}
}
