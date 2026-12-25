package main

import (
	"fmt"
)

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

func printSliceWithString(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}

func printSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}

type Verxtex struct {
	X, Y float64
}

// var m map[string]Verxtex

// map literals ----> initializing mutiple maps.
var m = map[string]Verxtex{
	"bell labs": Verxtex{
		234.343, -343.22,
	},
	// the Vertex can be omitted.
	"google": {
		343.22, -3333.22,
	},
}

func adder() func(int) int {
	sum := 0
	return func(x int) int {
		sum += x
		return sum
	}
}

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
	// var a [2]string
	// a[0] = "hello"
	// a[1] = "world"
	// fmt.Println(a[0], a[1])
	// fmt.Println(a)

	// primes := [4]int{2, 3, 5, 7}
	// fmt.Println(primes)

	// array operations
	// primes := [6]int{2, 3, 5, 7, 11, 13}

	// slices: takes values from lower index to previous value of higher index.
	// s := primes[1:4] //-------> includes val at index 1 to 3(omits 4)
	// fmt.Println(s)

	// names := [4]string{
	// 	"thor",
	// 	"spiderman",
	// 	"loki",
	// 	"drDoom",
	// }

	// fmt.Println(names)

	// a := names[1:] //----> this slice takes the last element as well
	// b := names[:2]
	// c := names[:]

	// fmt.Println(a)
	// fmt.Println(b)
	// fmt.Println(c)
	// a[0] = "xyz"

	// fmt.Println(a)
	// fmt.Println(b)

	// creating slice with make
	// a := make([]int, 5) // ----> length: 5 , capcity : 5

	// printSlice("a", a)

	// b := make([]int, 0, 5) // ----> length : 0, capacity : 5
	// printSlice("b", b)

	// c := b[:2] //---> length is 2, capacity: 5 (since it references to underlyring array b)
	// printSlice("c", c)

	// d := c[2:5] //---> length: 3, capacity: 3 (since it references the slice c)
	// printSlice("d", d)

	// create a tic-tac-toe board
	// slices of slices
	// board := [][]string{
	// 	[]string{"_", "_", "_"},
	// 	[]string{"_", "_", "_"},
	// 	[]string{"_", "_", "_"},
	// }

	// // The players take turns.
	// board[0][0] = "X"
	// board[2][2] = "O"
	// board[1][2] = "X"
	// board[1][0] = "O"
	// board[0][2] = "X"

	// for i := 0; i < len(board); i++ {
	// 	fmt.Printf("%s\n", strings.Join(board[i], " "))
	// }

	// var s []int
	// printSlice(s)

	// // append works on nil slices.
	// s = append(s, 0)
	// printSlice(s)

	// // The slice grows as needed.
	// s = append(s, 1)
	// printSlice(s)

	// // We can add more than one element at a time.
	// s = append(s, 2, 3, 4)
	// printSlice(s)

	// var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

	// range for of the for loop iterates over the slice
	// for i, v := range pow {
	// 	fmt.Printf("2** %d = %d \n", i, v)
	// }

	// pow := make([]int, 10)

	// for i := range pow {
	// 	pow[i] = 1 << uint(i) //== 2**i
	// }

	// for _, value := range pow {
	// 	fmt.Printf("%d \n", value)
	// }

	// A map maps keys to values: map can be craeted using a make function

	// m = make(map[string]Verxtex)

	// m["hola amigo"] = Verxtex{
	// 	32.2343, -34.344,
	// }

	// fmt.Println(m)

	// mutating maps

	// m := make(map[string]int)

	// m["Answer"] = 42
	// fmt.Println("The value: ", m["Answer"])

	// m["Answer"] = 48
	// fmt.Println("The value:", m["Answer"])

	// delete(m, "Answer") //--> does not delete the map but onyly the key and value
	// fmt.Println("The value: ", m["Ansewr"])

	// v, ok := m["Answer"]
	// fmt.Println("The value:", v, "present?", ok)

	// function closures ---> similar to js , function closures can reference a variable of it's surrouding lexical scope

	// pos, neg := adder(), adder()

	// for i := 0; i < 10; i++ {
	// 	fmt.Println(
	// 		pos(i),
	// 		neg(-2*i),
	// 	)
	// }

}
