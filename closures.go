package main

import (
	"fmt"
	"sort"
)

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

func filter(nums []int, keep func(int) bool) []int {
	var out []int
	for _, n := range nums {
		if keep(n) {
			out = append(out, n)
		}

	}
	return out
}

func makeMult(base int) func(int) int {
	return func(factor int) int {
		return base * factor
	}
}

func main() {
	a := 20
	func() {
		fmt.Println(a)
		a = 30
	}()
	fmt.Println(a)

	b := 40
	func() {
		fmt.Println(b)
		b := 50
		fmt.Println(b)
	}()
	fmt.Println(b)

	people := []Person{
		{"Pat", "Patterson", 37},
		{"Terri", "Terrison", 25},
		{"Fred", "Fredson", 18},
	}

	sort.Slice(people, func(i, j int) bool {
		return people[i].LastName < people[j].LastName
	})
	fmt.Println(people)

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filter(nums, func(n int) bool {
		return n > 5
	})
	fmt.Println(evens)

	double := makeMult(2)
	triple := makeMult(3)

	fmt.Println(double(5))
	fmt.Println(triple(5))

}
