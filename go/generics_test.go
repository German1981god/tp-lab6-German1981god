package main

import (
	"reflect"
	"testing"
)

func TestFirst(t *testing.T) {
	if v, ok := First([]int{1, 2, 3}); !ok || v != 1 {
		t.Errorf("got %v, %v", v, ok)
	}
	if _, ok := First([]int{}); ok {
		t.Error("expected ok=false for empty")
	}
}

func TestFilterAndReduce(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6}
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	if !reflect.DeepEqual(evens, []int{2, 4, 6}) {
		t.Errorf("Filter got %v", evens)
	}
	sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	if sum != 21 {
		t.Errorf("Reduce got %d", sum)
	}
	concat := Reduce([]string{"a", "b", "c"}, "", func(acc, s string) string { return acc + s })
	if concat != "abc" {
		t.Errorf("Reduce strings got %q", concat)
	}
}

func TestBox(t *testing.T) {
	b := NewBox(10)
	if b.Get() != 10 {
		t.Errorf("Get got %v", b.Get())
	}
	b.Set(20)
	if b.Get() != 20 {
		t.Errorf("Set got %v", b.Get())
	}
	mapped := Map(b, func(x int) string { return "val" })
	if mapped.Get() != "val" {
		t.Errorf("Map got %v", mapped.Get())
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum int got %d", got)
	}
	if got := Sum([]float64{1.5, 2.5}); got != 4.0 {
		t.Errorf("Sum float got %v", got)
	}
	if got := Sum([]int{}); got != 0 {
		t.Errorf("Sum empty got %d", got)
	}
}

type MyInt int

func TestSumDerivedType(t *testing.T) {
	// проверяем, что ~int включает производные типы
	got := Sum([]MyInt{1, 2, 3})
	if got != 6 {
		t.Errorf("Sum MyInt got %v", got)
	}
}
