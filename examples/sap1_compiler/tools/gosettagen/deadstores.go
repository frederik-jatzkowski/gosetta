//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/deadstores"
)

func main() {
	if err := deadstores.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
