package main

import (
	"fmt"
	"os"
	"tui-agent/pkg/interactive"
)

func main() {
	err := interactive.RunInstaller("")
	if err != nil {
		fmt.Println("Error running installer:", err)
		os.Exit(1)
	}
}
