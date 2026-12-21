//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/lowered"
)

func main() {
	if err := lowered.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
