// Command llmeval runs the empirical evaluation of Mindora's LLM layer (see ML/eval/PROGRESS.md).
// It never modifies production code: prompts are built by the real services.AIService.
package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: llmeval dataset [-out dir] | run [-config ../ML/eval/config/prelim.json]")
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "dataset":
		err = cmdDataset(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "llmeval:", err)
		os.Exit(1)
	}
}
