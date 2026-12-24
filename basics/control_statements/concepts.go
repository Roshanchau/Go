package main

import (
	"fmt"
	"math"
)

func sqrt(x float64) string {
	// similar to the for if statements do not have ()
	if x < 0 {
		return sqrt(-x) + "i"
	}
	// fmt.Sprint converts values into string
	return fmt.Sprint(math.Sqrt((x)))
}

func pow(x, n, lim float64) float64 {
	// inside if statements we can execute a short statement before the condition.
	if v := math.Pow(x, n); v < lim {
		return v
	} else { //we can access the variables if statement inside of else as well.
		fmt.Printf("%g >= %g \n", v, lim)
	}
	return lim
}

func main() {
	// sum := 1

	// the for loop expressions do not need to be surrounded by paranthesis()

	// for i := 0; i < 10; i++ {
	// 	sum += 1
	// }

	// for loop is go's while loop
	// for sum < 1000 {
	// 	sum += sum
	// }

	// fmt.Println(
	// 	pow(3, 2, 10),
	// 	pow(3, 3, 20),
	// )

	// fmt.Print("Go runs on")

	// switch os := runtime.GOOS; os {
	// case "darwin":
	// 	fmt.Println("macOS...")
	// case "linux":
	// 	fmt.Println("linux")
	// default:
	// 	fmt.Printf("%s. \n", os)

	// }

	// A defer statement defers the execution of a function until the surrounding function returns.

	// defer fmt.Println("world")

	// fmt.Println("hello")

	fmt.Println("counting")

	// stacking defers, Deferred function calls are pushed onto a stack.
	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}
