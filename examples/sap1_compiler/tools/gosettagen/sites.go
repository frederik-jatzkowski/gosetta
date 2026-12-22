//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/sites"
	"log"
)

func main() {
	if err := sites.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
