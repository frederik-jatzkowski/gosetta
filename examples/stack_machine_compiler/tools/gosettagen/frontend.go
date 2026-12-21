//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/frontend"
)

func main() {
	if err := frontend.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
