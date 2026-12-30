//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered"
)

func main() {
	if err := numbered.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
