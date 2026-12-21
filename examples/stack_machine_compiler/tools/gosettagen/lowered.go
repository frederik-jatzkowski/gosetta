//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/lowered"
)

func main() {
	if err := lowered.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
