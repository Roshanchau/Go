package main

import "fmt"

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

// vairables (variables outside a function should be decalred with var only ----> k:= 1 does not work)
var c, python, java bool

// variables with initializers.
var i, j int = 1, 2

func main() {
	// exports(objects of a class) come with capital first letter
	// fmt.Println(math.Pi)
	// fmt.Println(add(42, 13))
	// a, b := swap("hello", "world")
	// println(a, b)
	var i int
	// shorthand varaible declaration inside of a function
	k := 1
	fmt.Println(i, c, k, python, java)
}
