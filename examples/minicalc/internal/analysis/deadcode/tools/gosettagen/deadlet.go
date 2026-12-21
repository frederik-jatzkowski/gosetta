//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet"
)

func main() {
	if err := deadlet.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
