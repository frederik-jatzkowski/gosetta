//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/compiler"
)

func main() {
	if err := compiler.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
