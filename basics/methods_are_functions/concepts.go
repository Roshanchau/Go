package main

import (
	"fmt"
	"math"
)

// interface ----> interfaces in go are implemented implicity rather than declaring like implements in java, c++ or js/ts
type Abser interface {
	Abs() float64
}

// type I interface {
// 	M()
// }

type T struct {
	S string
}

// struc type
type vertex struct {
	X, Y float64
}

func (v *vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

// non-struct type
// methods can be decalred to a non-struct type as well.
type myfloat float64

func (f myfloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

// methods that we can use on a type since go does not have classes
// value reciever method to a type
// func (v vertex) abs() float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

// we can simply create a function to find the abs
// func abs(v vertex) float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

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

// here type T implements the interface I . but we don't have to explicitly declare it
// func (t T) M() {
// 	fmt.Println(t.S)
// }

func (t *T) M() {
	if t == nil {
		fmt.Println("<nil>")
		return
	}
	fmt.Println(t.S)
}

// func (f myfloat) Abs() float64 {
// 	if f < 0 {
// 		return float64(-f)
// 	}
// 	return float64(f)
// }

type Person struct {
	Name string
	Age  int
}

// implements the stringer interface
/*
	type Stringer interface{
		String() string
	}
*/
func (p Person) String() string {
	return fmt.Sprintf("%v, (%v years)", p.Name, p.Age)
}

func main() {
	// var a Abser
	// f := myfloat(-math.Sqrt2)
	// v := vertex{3, 4}
	// fmt.Println(v.abs())
	// f := myfloat(-math.Sqrt2)
	// fmt.Println(f.Abs())
	// v.Scale(10)
	// Scale(&v, 10)
	// fmt.Println(v.abs())
	// fmt.Println(abs(v))

	// a = f  // a MyFloat implements Abser interface
	// a = &v // a *Vertex implements Abser

	// fmt.Println(a.Abs())

	// var i I = T{"hello"}

	// var i I

	// interface values with nil underlying values
	// var t *T
	// i = t
	// describe(i)
	// i.M()

	// i = &T{"hello"}
	// describe(i)
	// i.M()

	// empty interface is equivalent to any, can be initialized with any tpye.
	// var i interface{} = "hello"

	// s := i.(string)
	// fmt.Println(s)

	// s, ok := i.(string)
	// fmt.Println(s, ok)

	// f, ok := i.(float64)
	// fmt.Println(f, ok)

	// f = i.(float64) //panic
	// fmt.Println(f)

	// describe(i)

	// i = 42
	// describe(i)

	// i = "helllo"
	// describe(i)

	a := Person{"Tony stark", 83}
	b := Person{"Tom holland", 234}

	// this println from the fmt pacakge uses the Stringer interface method String() to format the custom types in the required format i.e string
	fmt.Println(a, b)
}

func describe(i interface{}) {
	// This is the known as interface values which is nothing but a tuple of (value, type) of an interace
	fmt.Printf(" (%v , %T) \n", i, i)
}
