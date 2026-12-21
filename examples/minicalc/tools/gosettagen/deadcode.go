//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode"
)

func main() {
	if err := deadcode.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
