package main

import (
	"fmt"
	"os"
)

func main() {
	// processFile
	if err := processFile("no_such_file.txt"); err != nil {
		fmt.Println("processFile err:", err)
	}

	tmp, _ := os.CreateTemp("", "lab6-*.txt")
	name := tmp.Name()
	_, _ = tmp.WriteString("hello")
	_ = tmp.Close()
	if err := processFile(name); err != nil {
		fmt.Println("unexpected:", err)
	} else {
		fmt.Println("processFile ok")
	}
	_ = os.Remove(name)

	// safeCall
	fmt.Println(safeCall(5))
	fmt.Println(safeCall(-1))

	// generics
	nums := []int{1, 2, 3, 4, 5}
	if v, ok := First(nums); ok {
		fmt.Println("First:", v, ok)
	}
	if _, ok := First([]int{}); !ok {
		fmt.Println("First empty: ok=false")
	}
	fmt.Println("Filter:", Filter(nums, func(n int) bool { return n%2 == 0 }))
	fmt.Println("Reduce:", Reduce(nums, 0, func(acc, n int) int { return acc + n }))

	b := NewBox(10)
	mapped := Map(b, func(x int) string { return fmt.Sprint(x * 2) })
	fmt.Println("Map:", mapped.Get())

	fmt.Println("Sum int:", Sum([]int{1, 2, 3}))
	fmt.Println("Sum float:", Sum([]float64{1.5, 2.5}))
}
