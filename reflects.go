package main

import (
	"fmt"
	"reflect"
)

type AInt int
type BInt AInt

func main() {
	var e interface{} = BInt(10)

	//var e1 interface{} = 10

	s1 := 123

	// Kind returns the specific kind of this type.
	fmt.Println(reflect.TypeOf(e).Kind())

	fmt.Println(reflect.TypeOf(s1))

}
