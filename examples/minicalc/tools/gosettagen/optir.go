//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
)

func main() {
	if err := optir.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
