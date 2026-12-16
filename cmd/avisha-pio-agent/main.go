package main

import (
	"fmt"
	"os"
)

const (
	appName = "AViSha PIO Agent"
	version = "0.1.0-dev"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("%s %s\n", appName, version)
		return
	}

	fmt.Printf("%s %s\n", appName, version)
	fmt.Println("AI-powered PlatformIO development environment")
	fmt.Println()
	fmt.Println("The interactive terminal is under development.")
	fmt.Println("Use 'avisha-pio-agent version' to display the version.")
}