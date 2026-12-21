//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/types"
)

func main() {
	if err := types.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
