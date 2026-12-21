//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics"
)

func main() {
	if err := semantics.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
