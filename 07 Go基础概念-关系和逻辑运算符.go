package main

import (
	"fmt"
	"reflect"
)

func main() {
	// 大于 小于
	fmt.Println(100 > 99)
	fmt.Println(100 < 99)
	// 是否相等, = 和 == 的区别
	fmt.Println("a" == "b")
	fmt.Println(3.14 == 3.14)

	s1 := "lushuang"
	s2 := "lulong"
	// xxx := s1 == s2
	fmt.Println("s1和s2相等:", s1 == s2)
	fmt.Println("s1和s2不相等:", s1 == s2)
	fmt.Println("s1 > s2:", s1 > s2)
	fmt.Println("s1 < s2:", s1 < s2)
	// 逻辑与和逻辑或 && ||
	n1 := 1
	n2 := 1
	n3 := 2
	// 与：所有表达式都为true，最终结果才为true
	fmt.Println(n1 == n2 && n2 == n3)
	// 或：任意一个为true，结果为true
	fmt.Println(n1 == n2 || n2 == n3)
	fmt.Println(n1 == n2 || reflect.TypeOf(n3).Kind() == reflect.String)
}
