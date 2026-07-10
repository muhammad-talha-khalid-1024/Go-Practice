// identifiers And Keywords

package main

import "fmt"

func main() {
	var _myInt int = 10
	var MyInt int = 10
	fmt.Println(_myInt)
	fmt.Println(MyInt)

	var cannotUserCommas int = 10_000_000
	fmt.Println(cannotUserCommas)
}
