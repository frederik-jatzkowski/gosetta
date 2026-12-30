//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered"
)

func main() {
	if err := numbered.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
