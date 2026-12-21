//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved"
)

func main() {
	if err := resolved.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
