package main

import (
	"fmt"
	"math"
)

// struc type
type Verxtex struct {
	X, Y float64
}

// non-struct type
// methods can be decalred to a non-struct type as well.
type myfloat float64

// methods that we can use on a type since go does not have classes
func (v Verxtex) abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (f myfloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

func main() {

	// v := Verxtex{3, 4}
	// fmt.Println(v.abs())
	f := myfloat(-math.Sqrt2)
	fmt.Println(f.Abs())
}
