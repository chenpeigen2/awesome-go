package main

import "fmt"

func foo(i int, c chan int) {
	c <- i
	fmt.Println("send:", i)
}

func main() {
	c := make(chan int)
	go foo(123, c)
	res := <-c
	fmt.Println("receive:", res)
}
