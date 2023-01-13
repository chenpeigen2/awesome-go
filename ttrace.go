package main

import "fmt"

// https://blog.csdn.net/weixin_40165163/article/details/92422524
func main() {
	for i := 0; i < 5; i++ {
		fun(i)
	}

	prvKey, pubKey := generateKeys()
	fmt.Println(string(prvKey))
	fmt.Println(string(pubKey))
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
