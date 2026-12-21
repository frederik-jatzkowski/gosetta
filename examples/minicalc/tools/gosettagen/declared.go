//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/declared"
)

func main() {
	if err := declared.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
