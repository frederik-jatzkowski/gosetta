//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/construct"
	"log"
)

func main() {
	if err := construct.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
