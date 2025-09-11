package main

import (
	"fmt"

	"github.com/yyle88/tern/zerotern"
)

func main() {
	// Direct zero-value comparison
	result := zerotern.VV("non-zero", "fallback")
	fmt.Println(result) // Output: non-zero

	// Function-based fallback for zero values
	result = zerotern.VF("", func() string { return "fallback func" })
	fmt.Println(result) // Output: fallback func
}
