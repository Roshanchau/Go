package main

import "fmt"

// Type parameteres are expected  in the index function
// comparable allows the comparison between type T and the type of the value passed
// comparable allows == and != operation with the type T values
func index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

func main() {
	// index works on a slice of integers
	si := []float64{10.2, 2.0, 1.5, -1.0}
	fmt.Println(index(si, 1.5))

	// index also works on a slice of strings
	ss := []string{"foo", "bar", "baz"}
	fmt.Println(index(ss, "hello"))
}
