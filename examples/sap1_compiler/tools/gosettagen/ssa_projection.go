//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/project"
	"log"
)

func main() {
	if err := project.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
