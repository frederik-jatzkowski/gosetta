//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"log"
)

func main() {
	if err := machine.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
