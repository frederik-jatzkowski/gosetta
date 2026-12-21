//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/validation"
)

func main() {
	if err := validation.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
