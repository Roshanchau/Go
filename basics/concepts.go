package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

// named function with a single return
//
//	When two or more consecutive named function parameters share a type, you can omit the type from all but the last.
func add(x, y int) int {
	return x + y
}

// named function with multiple returns should be closed inside of a paranthesis.
func swap(x, y string) (string, string) {
	return y, x
}

// naked return , we can use named returns where the variable inside the func carry the meaning of the named return
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

// vairables (variables outside a function should be decalred with var only ----> k:= 1 does not work , it's done to seperate the variables outside of a func and inside of a func, since the compiler constructs the code differently which makes it clean and easier to debug )
var c, python, java bool

// variables with initializers.
var j int = 1

// basic types in go
// grouped variable declaration and initialization.
var (
	toBe   bool       = false
	maxInt uint64     = 1<<64 - 1
	z      complex128 = cmplx.Sqrt(-5 + 12i)
)

// zero values: varaibles declared without an explicit initial value:
var i int     //---- > initialized as 0
var f float64 // ------> initialized as 0
var b bool    /// ----> initialized as false
var s string  // ----> initialized as ""

func main() {
	// exports(objects of a class) come with capital first letter
	// fmt.Println(math.Pi)
	// fmt.Println(add(42, 13))
	// a, b := swap("hello", "world")
	// println(a, b)
	// var i int
	// shorthand varaible declaration inside of a function
	// k := 1
	// fmt.Println(i, c, k, python, java)
	// fmt.Printf("Type: %T Value: %v\n", toBe, toBe)
	// fmt.Printf("Type: %T Value: %v\n", maxInt, maxInt)
	// fmt.Printf("Type: %T Value: %v\n", z, z)

	// fmt.Printf("%v %v %v %q\n", i, f, b, s)

	// type conversions T(v) converts the value v to the type T
	var x, y int = 3, 4
	var f float64 = math.Sqrt(float64(x*x + y*y))
	var z uint = uint(f)
	fmt.Println(x, y, z)
}
