//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability"
)

func main() {
	if err := reachability.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
