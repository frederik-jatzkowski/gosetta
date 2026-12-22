//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/remove"
	"log"
)

func main() {
	if err := remove.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
