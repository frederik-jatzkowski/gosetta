//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/project"
)

func main() {
	if err := project.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
