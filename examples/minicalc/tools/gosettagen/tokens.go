//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tokens"
)

func main() {
	if err := tokens.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
