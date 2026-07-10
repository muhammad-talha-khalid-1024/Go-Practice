// first Class Function

package main

import "fmt"

type operation func(int, int) int

func double(x int) int {
	return x * 2
}

func triple(x int) int {
	return x * 3
}

func apply(f func(int) int, x int) int {
	return f(x)
}

func multiplyBy(multiplier int) func(int) int {
	return func(i int) int {
		return i * multiplier
	}
}

// we can use multipler function more effeciently with the help of type class
func arthimeticOperation(op string) operation {
	switch op {
	case "add":
		return func(i1, i2 int) int {
			return i1 + i2
		}
	case "sub":
		return func(i1, i2 int) int {
			return i1 - i2
		}
	case "mul":
		return func(i1, i2 int) int {
			return i1 * i2
		}
	case "div":
		return func(i1, i2 int) int {
			return i1 / i2
		}
	default:
		return func(i1, i2 int) int {
			return i1 % i2
		}
	}
}

func main() {
	fiveTime := func(x int) int {
		return x * 5
	}
	resultDouble := apply(double, 5)
	resultTriple := apply(triple, 5)
	resultFiveTimes := apply(fiveTime, 5)

	fmt.Println("Double function:", resultDouble)
	fmt.Println("Triple function:", resultTriple)
	fmt.Println("FiveTimes function:", resultFiveTimes)

	multiplyByTwo := multiplyBy(2)
	multiplyByThree := multiplyBy(3)

	result1 := multiplyByTwo(5)
	result2 := multiplyByThree(3)
	result3 := multiplyByTwo(3)
	result4 := multiplyByThree(5)

	fmt.Println("Multiply by five by two function:", result1)
	fmt.Println("Multiply by three by three function:", result2)
	fmt.Println("Multiply by three by two function:", result3)
	fmt.Println("Multiply by five by three function:", result4)

	operator := "div"
	var perform operation
	perform = arthimeticOperation(operator)
	result := perform(6, 2)
	fmt.Printf("The %s operation result is %d\n", operator, result)
}
