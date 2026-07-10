// Packages, Import, Export

package main

import (
	"fmt"
	"math"

	internal "github.com/muhammad-talha-khalid-1024/package-example/math"
)

func main() {
	result := internal.Add(2, 2)
	fmt.Println(result)

	mathPkg := math.Abs(2)
	fmt.Println(mathPkg)
}
