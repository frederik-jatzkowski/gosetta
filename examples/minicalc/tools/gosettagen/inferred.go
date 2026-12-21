//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
)

func main() {
	if err := inferred.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
