// slices

package main

import "fmt"

func main() {
	// Nil slice
	var a []int
	fmt.Println("value of a nil slice =>>> ", a == nil)

	// Empty slice
	a = []int{}
	fmt.Println("value of a empty slice =>>> ", a == nil)

	// Make function
	b := make([]int, 5)
	fmt.Println("make of int b =>>> ", b)
	fmt.Println("make of int b length =>>> ", len(b))
	fmt.Println("make of int b capacity =>>> ", cap(b))

	c := make([]string, 5, 10)
	fmt.Println("make of string c =>>> ", c)
	fmt.Println("make of string c length =>>> ", len(c))
	fmt.Println("make of string c capacity =>>> ", cap(c))

	// Append function
	d := make([]int, 5)
	d = append(d, 10)
	d = append(d, 15, 20, 25)
	fmt.Println("make of int d =>>> ", d)
	fmt.Println("make of int d length =>>> ", len(d))
	fmt.Println("make of int d capacity =>>> ", cap(d))

	e := []int{30, 35, 40, 45, 50}
	f := append(d, e...)
	fmt.Println("make of int f =>>> ", f)
	fmt.Println("make of int f length =>>> ", len(f))
	fmt.Println("make of int f capacity =>>> ", cap(f))

	aa := []int{1, 2, 3, 4, 5}
	bb := aa[2:4]
	fmt.Println("slice of int bb =>>> ", bb)
	fmt.Println("slice of int bb length =>>> ", len(bb))
	fmt.Println("slice of int bb capacity =>>> ", cap(bb))

	cc := aa[3:]
	fmt.Println("slice of int cc =>>> ", cc)
	fmt.Println("slice of int cc length =>>> ", len(cc))
	fmt.Println("slice of int cc capacity =>>> ", cap(cc))

	dd := aa[:4]
	fmt.Println("slice of int dd =>>> ", dd)
	fmt.Println("slice of int dd length =>>> ", len(dd))
	fmt.Println("slice of int dd capacity =>>> ", cap(dd))

	ee := aa[:]
	fmt.Println("slice of int ee =>>> ", ee)
	fmt.Println("slice of int ee length =>>> ", len(ee))
	fmt.Println("slice of int ee capacity =>>> ", cap(ee))

	ff := aa[2:5:5]
	ff = append(ff, 100)
	fmt.Println("slice of int ff =>>> ", ff)
	fmt.Println("slice of int ff length =>>> ", len(ff))
	fmt.Println("slice of int ff capacity =>>> ", cap(ff))

	// copy function
	gg := make([]int, 6)
	copy(gg, aa)
	fmt.Println("slice of int gg =>>> ", gg)
	fmt.Println("slice of int gg length =>>> ", len(gg))
	fmt.Println("slice of int gg capacity =>>> ", cap(gg))

	hh := make([]int, 2)
	copy(hh, aa)
	fmt.Println("slice of int hh =>>> ", hh)
	fmt.Println("slice of int hh length =>>> ", len(hh))
	fmt.Println("slice of int hh capacity =>>> ", cap(hh))

}
