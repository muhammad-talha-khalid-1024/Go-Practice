// for Loop

package main

import "fmt"

func main() {
	a := 10

	for a > 0 {
		fmt.Println(a)
		a--
	}

	b := 0
	for {
		fmt.Println(b)
		b++

		if b == 10 {
			break
		}
	}

	c := 17
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d * %d = %d\n", c, i, c*i)
	}

	d := [5]int{1, 2, 3, 4, 5}
	for index, value := range d {
		fmt.Printf("index: %d, value %d\n", index, value)
	}

	nameInChinease := "穆罕默德·塔尔哈·哈鲁德"
	// nameInChinease := "abcd"
	for index, runeValue := range nameInChinease {
		fmt.Printf("Index: %d, Rune Value: %c\n", index, runeValue)
	}

	ages := map[string]int{
		"Muhammad Talha Khalid": 27,
		"Zaid Mansoor":          28,
	}

	for name, age := range ages {
		fmt.Printf("%s is %d years old.\n", name, age)
	}
}
