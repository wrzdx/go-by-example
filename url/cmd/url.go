package main

import (
	"fmt"
	"log"

	"github.com/wrzdx/go-by-examples/url"
)

func main() {
	uri, err := url.Parse("https://github.com/wrzdx")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Scheme:", uri.Scheme)
	fmt.Println("Host :", uri.Host)
	fmt.Println("Path :", uri.Path)
	fmt.Println(uri)
}
