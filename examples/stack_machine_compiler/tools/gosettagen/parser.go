//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax/parser"
)

func main() {
	if err := parser.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
