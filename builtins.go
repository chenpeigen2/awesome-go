package main

import "fmt"

func mapmapmap() {
	mm := make(map[string]string)
	mm["France"] = "paris"
	mm["China"] = "BeiJing"
	for key := range mm {
		fmt.Printf("key is: %d\n", key)
	}
	delete(mm, "France")
	for key := range mm {
		fmt.Printf("key is: %d\n", key)
	}
}

func main() {
	mapmapmap()
}
