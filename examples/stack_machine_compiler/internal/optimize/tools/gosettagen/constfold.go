//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold"
)

func main() {
	if err := constfold.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
