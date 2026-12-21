//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
)

func main() {
	if err := symbols.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
