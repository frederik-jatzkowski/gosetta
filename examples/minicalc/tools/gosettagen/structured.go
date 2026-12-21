//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/structured"
)

func main() {
	if err := structured.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
