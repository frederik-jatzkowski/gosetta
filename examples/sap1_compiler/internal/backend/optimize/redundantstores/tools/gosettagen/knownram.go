//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/knownram"
	"log"
)

func main() {
	if err := knownram.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
