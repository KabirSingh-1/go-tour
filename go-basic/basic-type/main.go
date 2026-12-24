package main

import (
	"fmt"
	"math/cmplx"
)

var (
	ToBe   bool       = false
	MaxInt uint32     = 1<<32 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

func main() {
	fmt.Printf("ToBe: %v\n", ToBe)
	fmt.Printf("MaxInt: %v\n", MaxInt)
	fmt.Printf("z: %v\n", z)
}
