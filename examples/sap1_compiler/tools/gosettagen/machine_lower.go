//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/lower"
	"log"
)

func main() {
	if err := lower.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
