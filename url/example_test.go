package url_test

import (
	"fmt"
	"log"

	"github.com/wrzdx/go-by-examples/url"
)

func ExampleParse() {
	uri, err := url.Parse(
		"https://github.com/wrzdx",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(uri)
	// Output:
	// https://github.com/wrzdx
}
