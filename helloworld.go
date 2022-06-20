package main

import "fmt"
import "rsc.io/quote"

func helloworld() {
	fmt.Println("hello world")
	//import the rsc.io/quote package and add a call to its Go function.
	fmt.Println(quote.Go())
}
