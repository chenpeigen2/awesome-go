package main

import "fmt"

func foo(i int, c chan int) {
	c <- i
	fmt.Println("send:", i)
}

// func main() {
// 	c := make(chan int)
// 	go foo(0, c)
// 	res := <-c
// 	fmt.Println("receive:", res)
// }

// type Reader interface {
// 	Read() int
// }

// type MyStruct1 struct {
// 	X Reader
// 	Y int
// }

// type Foo struct {
// 	a, b int
// }

// func (f *Foo) Read() int {
// 	return f.a + f.b
// }

// func main() {
// 	ms := &MyStruct1{}
// 	fmt.Printf("%T %v\n", ms, ms)

// 	ms.Y = 3
// 	fmt.Printf("%T %v\n", ms, ms)

// 	ms.X = &Foo{8, 9}
// 	fmt.Printf("%T %v\n", ms, ms)
// 	fmt.Printf("%T %v\n", ms.X, ms.X)
// 	fmt.Printf("%T %v\n", ms.X.Read(), ms.X.Read())
// }
