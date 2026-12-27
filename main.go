// Command go-contracts checks Go application lifecycle and dependency contracts.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer)
}
