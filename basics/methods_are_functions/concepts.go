package main

import (
	"fmt"
	"math"
)

// struc type
type vertex struct {
	X, Y float64
}

// non-struct type
// methods can be decalred to a non-struct type as well.
type myfloat float64

// methods that we can use on a type since go does not have classes
// value reciever method to a type
// func (v vertex) abs() float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

// we can simply create a function to find the abs
func abs(v vertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// pointer reciever --> recieves the original value of the struct literal
// ----> on removing * we get the copy of the struct v and hence the original value of the struct cannot be scaled.
// func (v *vertex) Scale(f float64) {
// 	v.X = v.X * f
// 	v.Y = v.Y * f
// }

// simply creating a funciton for above type method.
func Scale(v *vertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func (f myfloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

func main() {

	v := vertex{3, 4}
	// fmt.Println(v.abs())
	// f := myfloat(-math.Sqrt2)
	// fmt.Println(f.Abs())
	// v.Scale(10)
	Scale(&v, 10)
	// fmt.Println(v.abs())
	fmt.Println(abs(v))
}
