//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/resolved/tree"
	"log"
)

func main() {
	if err := resolvedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
