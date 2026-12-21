//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed/tree"
	"log"
)

func main() {
	if err := typedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
