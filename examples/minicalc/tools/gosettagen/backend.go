//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/backend"
)

func main() {
	if err := backend.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
