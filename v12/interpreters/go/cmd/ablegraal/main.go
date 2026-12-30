package main

import (
	"fmt"
	"os"

	"able/interpreter-go/pkg/graal"
	"able/interpreter-go/pkg/profilehook"
)

func main() {
	stopProfile, err := profilehook.StartFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	graal.TradeMemoryForTime()
	graal.StoreParsedLibraries()
	exitCode := graal.Command(os.Args[1:])
	if stopProfile != nil {
		if err := stopProfile(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			if exitCode == 0 {
				exitCode = 1
			}
		}
	}
	os.Exit(exitCode)
}
