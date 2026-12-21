//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize"
)

func main() {
	if err := optimize.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
