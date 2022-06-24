package main

import (
	"fmt"
	"golang.org/x/sys/unix"
	"time"
)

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

func see(s string) {
	//runtime.LockOSThread()

	a := time.Now()
	for i := 1; i < 20000; i++ {
		//runtime.Gosched()
		var sum int
		sum = 1
		sum = sum * i
		fmt.Println("sum:", sum)
		fmt.Println("s:", s)
		getid("see " + s)
		//fmt.Println("cpus:", runtime.StackRecord{})
		//fmt.Println("cpus:", runtime.LockOSThread)
	}
	fmt.Println(time.Since(a))
}
func getid(s string) {
	pid := unix.Getpid()
	fmt.Println(s+" Getpid", pid)
	//fmt.Println(s+" Getppid", unix.Getppid())

	//pgid, _ := unix.Getpgid(pid)
	//fmt.Println(s+" Getpgid", pgid)
	//
	//fmt.Println(s+" Gettid", unix.Gettid())
	//
	//sid, _ := unix.Getsid(pid)
	//fmt.Println(s+" Getsid", sid)
	//
	//fmt.Println(s+" Getegid", unix.Getegid())
	//fmt.Println(s+" Geteuid", unix.Geteuid())
	//fmt.Println(s+" Getgid", unix.Getgid())
	//fmt.Println(s+" Getuid", unix.Getuid())
}

//https://learnku.com/docs/gobyexample/2020/work-pool-worker/6285
func main() {

	go see("hello")
	go see("world")
	getid("main")
	time.Sleep(20 * time.Second)

}
