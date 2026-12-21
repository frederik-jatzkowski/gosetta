//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared/tree"
	"log"
)

func main() {
	if err := declaredtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
