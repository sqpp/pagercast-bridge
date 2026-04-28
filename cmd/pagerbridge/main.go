package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/debug"

	"pagerbridge/internal/app"
	"pagerbridge/internal/ui"
)

func main() {
	showVersion := flag.Bool("version", false, "print build info and exit")
	flag.BoolVar(&ui.Debug, "debug", false, "verbose CLI (full radio detail, unset GPIO/USB, empty fields) and GTK build hint when UI falls back to console")
	flag.Parse()

	if *showVersion {
		printVersion()
		os.Exit(0)
	}

	ctx := context.Background()
	if err := app.Run(ctx); err != nil {
		log.Fatalf("pagerbridge failed: %v", err)
	}
}

func printVersion() {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("pagerbridge: no build info")
		return
	}
	fmt.Println("pagerbridge")
	fmt.Println("go:", bi.GoVersion)
	fmt.Println("module:", bi.Main.Path, bi.Main.Version)
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" || s.Key == "vcs.time" {
			fmt.Println(s.Key+":", s.Value)
		}
	}
}
