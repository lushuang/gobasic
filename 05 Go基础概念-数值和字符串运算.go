package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	numOperations(100, 5)
	stringOperations("Hello", "World")
	fmt.Println()
	fmt.Println("PI =", printPi())
}

func numOperations(a, b int) {
	fmt.Printf("%d + %d = %d\n", a, b, a+b)
	fmt.Printf("%d - %d = %d\n", a, b, a-b)
	fmt.Printf("%d * %d = %d\n", a, b, a*b)
	fmt.Printf("%d ÷ %d = %f\n", a, b, float64(a)/float64(b))
	fmt.Printf("%d ％ %d = %d\n", a, b, a%b)
}

func stringOperations(a, b string) {
	fmt.Printf("a和b拼接后:%s\n", fmt.Sprintf("%s %s", a, b))
	ab := a + " " + b
	fmt.Printf("ab:%s,类型是:%s", ab, reflect.TypeOf(ab))
}

func printPi() float64 {
	return math.Pi
}
