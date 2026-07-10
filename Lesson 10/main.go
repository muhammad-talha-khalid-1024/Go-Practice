// arrays

package main

import "fmt"

func main() {
	var a [5]int
	fmt.Println("value of a =>>> ", a)

	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("value of b =>>> ", b)

	c := [5]int{5, 2: 10, 50}
	fmt.Println("value of c =>>> ", c)

	d := [...]int{3, 4, 1, 2}
	fmt.Println("value of d =>>> ", d)

	fmt.Println("length of d =>>> ", len(d))

	e := a[2]
	fmt.Println("value of e =>>> ", e)

	f := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println("value of f =>>> ", f)

	g := [][]int{{1, 2, 3, 4, 5}, {9, 8, 7, 6}}
	fmt.Println("value of g =>>> ", g)
	fmt.Println("length of g =>>> ", len(g))
	fmt.Println("length of g first index =>>> ", len(g[0]))
	fmt.Println("length of g second index =>>> ", len(g[1]))
}
