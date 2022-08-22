package main

import (
	"net/http"
	//Package http provides HTTP client and server implementations.
)

func main() {
	//parameter 1 : string pattern matching ; parameter 2: Handler
	http.Handle("/", http.FileServer(http.Dir(".")))
	http.ListenAndServe(":8080", nil)
}
