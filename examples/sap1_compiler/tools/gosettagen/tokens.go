//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/tokens"
	"log"
)

func main() {
	if err := tokens.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
