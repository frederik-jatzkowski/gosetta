//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/backend"
)

func main() {
	if err := backend.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
