//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/hints/tree"
	"log"
)

func main() {
	if err := hintstree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
