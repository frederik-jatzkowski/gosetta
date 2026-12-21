//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax"
)

func main() {
	if err := syntax.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
