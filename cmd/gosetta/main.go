package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/frederik-jatzkowski/gosetta/internal/application/stage"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		printUsage(os.Stdout)
		return 0
	}
	if len(args) != 2 || (args[0] != "gen" && args[0] != "build") {
		printUsage(os.Stderr)
		return 2
	}
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	app := stage.NewApp(dir, os.Stdout, os.Stderr)
	switch args[0] {
	case "gen":
		err = app.Generate(ctx, args[1])
	case "build":
		err = app.Build(ctx, args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gosetta:", err)
		return 1
	}
	return 0
}

func printUsage(output *os.File) {
	fmt.Fprintln(output, "Usage: gosetta gen <pkg> | gosetta build <pattern>")
}
