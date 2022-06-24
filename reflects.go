package main

import (
	"fmt"
	"reflect"
)

type AInt int
type BInt AInt

func main() {
	var e interface{} = BInt(10)
	fmt.Println(reflect.TypeOf(e).Kind())
}
