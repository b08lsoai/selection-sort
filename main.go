package main

import (
	"fmt"
	"selection-sort/sortodd"
)

func main() {
	arr := []int{3, 4, 6, 2, 8}
	sortodd.SelectionSortOdds(arr)
	fmt.Println(arr)
}
