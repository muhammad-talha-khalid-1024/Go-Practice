// Init Function
// basically first run the init function but if you import the packages then it will triggered firstly import packages init alphabetically.

package main

import (
	"fmt"

	_ "github.com/muhammad-talha-khalid-1024/init-exmaple/init"
)

func init() {
	fmt.Println("This is init function 1")
}

func init() {
	fmt.Println("This is init function 2")
}

func init() {
	fmt.Println("This is init function 3")
}

func main() {
	fmt.Println("This is main function")
}
