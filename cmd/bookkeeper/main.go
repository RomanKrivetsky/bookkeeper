package main

import (
	"flag"
	"fmt"
)

var (
	Version   = "unknown"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("bookkeeper v%s (Git commit: %s, build date: %s)\n", Version, GitCommit, BuildDate)
		return
	}

	fmt.Println("Under construction...")
}
