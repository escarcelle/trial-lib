// Command hello greets whoever starts it.
package main

import (
	"fmt"
	"os"
)

// version is set when it is built for a release.
var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	fmt.Println("Hello, whoever you are.")
}
