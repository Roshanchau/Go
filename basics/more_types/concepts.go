package main

import "fmt"

// struct is a collection of fields.

// - type → declares a new type.
// - Vertex → name of the new type.
// - struct → indicates that this type is a structure containing fields.
// - X int → declares a field named X with type int.
// - Y int → declares a field named Y with type int.
type Valkyrie struct {
	X int
	Y int
}

// struct literals ---> denotes a newly allocated value by listing the values of it's fields
var (
	v1 = Valkyrie{1, 2} //----> is a struct literal
	v2 = Valkyrie{X: 1}
	v3 = Valkyrie{}
	p  = &Valkyrie{1, 2}
)

func main() {
	// i, j := 43, 343

	// // unlike in c , operations can not be performed in pointers refering to a memory address.
	// p := &i //pointer to i

	// fmt.Println(*p) //dereferencing pointer to i i.e value of i

	// *p = 21

	// fmt.Println(i)

	// p = &j

	// *p = *p / 32

	// fmt.Println(j)

	// fmt.Println(Valkyrie{2, 34})

	// initializing a variable of struct Valkyrie which is a collection of integer fields.
	// v := Valkyrie{1, 2}

	// v.X = 4
	// fmt.Println(v)

	// pointer to a struct
	// p := &v
	// p.X = 343 //go provides this syntactic sugar of just writing p.X instead of *p.X
	// fmt.Println(v1, v2, v3, p)

	// arrays
	var a [2]string
	a[0] = "hello"
	a[1] = "world"
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	primes := [4]int{2, 3, 5, 7}
	fmt.Println(primes)
}
