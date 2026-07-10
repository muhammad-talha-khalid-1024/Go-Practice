// strings Runes And Bytes

package main

import (
	"fmt"
)

func main() {
	// byte data of string
	name := "Muhammad Talha Khalid"
	byteOfFirstLetter := name[0]
	fmt.Println("Byte of first letter ", byteOfFirstLetter)
	byteOfLastLetter := name[len(name)-1]
	fmt.Println("Byte of last letter ", byteOfLastLetter)

	// convert byte data of string into string
	firstLetter := string(byteOfFirstLetter)
	fmt.Println("Byte to string conversion of first letter ", firstLetter)
	lastLetter := string(byteOfLastLetter)
	fmt.Println("Byte to string conversion of last letter ", lastLetter)

	// convert rune into string
	var b rune = 'x'
	fmt.Println("Rune value of string ", b)
	fmt.Println("Rune convert into string ", string(b))

	// convert byte into string
	var c byte = 'x'
	fmt.Println("Byte value of string ", c)
	fmt.Println("Byte convert into string ", string(c))

	fmt.Println("Byte and Rune work simultaneously")

	// convert string into rune
	runeName := []rune(name)
	fmt.Println(runeName)

	// convert string into byte
	byteName := []byte(name)
	fmt.Println(byteName)

	// string to slice
	bb := name[2:15]
	fmt.Println("slice of string value bb =>>> ", bb)

	cc := name[3:]
	fmt.Println("slice of string value cc =>>> ", cc)

	dd := name[:4]
	fmt.Println("slice of string value dd =>>> ", dd)

	ee := name[:]
	fmt.Println("slice of string value ee =>>> ", ee)

	nameInChinease := "穆罕默德·塔尔哈·哈鲁德"
	unicodeString := []rune(nameInChinease)
	fmt.Println("Rune value of string ", unicodeString)
	firstCharacter := unicodeString[0]
	fmt.Println("Rune convert into string of first letter ", string(firstCharacter))
}
