package main

import "fmt"

type MyString string

type Person struct {
	Name  string
	Age   int
	Email string
}

func (m Person) String() string {
	return fmt.Sprintf("MyString=%s", m.Name)
}

func (m MyString) String() string {
	return fmt.Sprintf("MyString=%s", string(m))
}

// https://blog.csdn.net/weixin_40165163/article/details/92422524
func main() {
	//for i := 0; i < 5; i++ {
	//	fun(i)
	//}
	//
	//prvKey, pubKey := generateKeys()
	//fmt.Println(string(prvKey))
	//fmt.Println(string(pubKey))

	//getBaidu()

	//a := MyString("hello world")
	//fmt.Print(a)

	p := &Person{
		Name:  "erfe",
		Age:   1,
		Email: "dfdsfaasf",
	}

	fmt.Print(p)
}

func fun(p int) {
	trace(p)
	defer untrace(p)
}

func untrace(p int) {
	fmt.Println(p, "enter")
}

func trace(p int) {
	fmt.Println(p, "leave")
}
