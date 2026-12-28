package main

import (
	"fmt"
)

func sum(s []int, c chan int) {
	sum := 0
	for _, v := range s {
		sum += v
	}

	c <- sum //send sum to c
}

// select statement lets a go routine wait on multiple communication operations whenever one operation is ready
// It waits for either:
// 1. Someone to receive the value sent through c.
// 2. Someone to send a value through quit.

func fibonacci(c, quit chan int) {
	x, y := 0, 1
	for {
		select {
		case c <- x:
			x, y = y, x+y
		case <-quit:
			fmt.Println("quit")
			return
		}
	}
}

func main() {
	// s := []int{7, 2, 8, -9, 4, 0}

	// c := make(chan int)

	// below goroutines are the senders to the channel

	// go sum(s[:len(s)/2], c)
	// go sum(s[len(s)/2:], c)

	// the main go-routine is a reciever
	// x, y := <-c, <-c //recieve from c

	// fmt.Println(x, y, x+y)

	// buffered channel of capacity 2
	// ch := make(chan int)

	// ch <- 1
	// ch <- 2
	// fmt.Println(<-ch)
	// fmt.Println(<-ch)

	c := make(chan int)
	quit := make(chan int)
	go func() {
		for i := 0; i < 10; i++ {
			fmt.Println(<-c)
		}
		quit <- 0
	}()
	fibonacci(c, quit)
}
