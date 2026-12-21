//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/middle"
)

func main() {
	if err := middle.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
