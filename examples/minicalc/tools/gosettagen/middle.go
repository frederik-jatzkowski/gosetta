//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/middle"
)

func main() {
	if err := middle.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
