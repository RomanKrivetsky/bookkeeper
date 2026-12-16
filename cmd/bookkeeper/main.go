package main

import (
	"flag"
	"fmt"
)

const unknownValue = "unknown"

var (
	Version   = unknownValue
	GitCommit = unknownValue
	BuildDate = unknownValue
)

func main() {
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		versionPrefix := "v"
		if Version == unknownValue {
			versionPrefix = ""
		}
		fmt.Printf("BookKeeper %s%s (Git commit: %s, build date: %s)\n", versionPrefix, Version, GitCommit, BuildDate)
		return
	}

	fmt.Println("Under construction...")
}
