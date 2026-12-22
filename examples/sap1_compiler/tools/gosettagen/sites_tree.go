//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites/tree"
	"log"
)

func main() {
	if err := sitestree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
