package main

import (
	"fmt"

	"github.com/yyle88/tern/slicetern"
)

func main() {
	slice := []string{"a", "b", "c"}

	// Get the first element
	first := slicetern.V0(slice)
	fmt.Println(first) // Output: a

	// Get an element by index
	second := slicetern.VX(slice, 1)
	fmt.Println(second) // Output: b

	// Access an out-of-bounds index safely
	safeAccess := slicetern.VX(slice, 5)
	fmt.Println(safeAccess) // Output: (blank string)

	// Access an empty slice safely
	var emptySlice []int
	safeFirst := slicetern.V0(emptySlice)
	fmt.Println(safeFirst) // Output: 0
}
