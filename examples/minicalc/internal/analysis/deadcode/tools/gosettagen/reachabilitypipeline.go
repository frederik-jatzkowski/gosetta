//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachabilitypipeline"
)

func main() {
	if err := reachabilitypipeline.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
