//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/compiler"
)

func main() {
	if err := compiler.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
