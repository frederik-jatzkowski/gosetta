//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/frontend"
	"log"
)

func main() {
	if err := frontend.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
