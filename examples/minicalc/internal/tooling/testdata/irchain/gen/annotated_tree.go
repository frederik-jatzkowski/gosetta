//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated/tree"
	"log"
)

func main() {
	if err := annotatedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
