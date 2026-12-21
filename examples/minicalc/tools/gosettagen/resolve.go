//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/resolve"
)

func main() {
	if err := resolve.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
