// Go Modules, Dependency Management

// first run the command (go mod init github.com/{username}/{Modulename})
// if need to download color we can download from: command (go get github.com/fatih/color )
// (go mode tidy) is a command to update or add missing package
// if need to download package just run the command (go get {package url from github})

package main

import (
	"fmt"

	"github.com/fatih/color"
)

func main() {
	str := color.BlueString("Hello world")
	fmt.Println(str)
}
