package main

import (
	"fmt"
)

// 定义一个空接口
type EmptyInterface interface{}

// 定义一个type switch进行判断interface类型
func getType(i interface{}) {
	switch t := i.(type) {
	case int:
		fmt.Println("这是一个int类型:", t)
	case string:
		fmt.Println("这是一个string类型:", t)
	case nil:
		fmt.Println("这是一个空类型:", t)
	default:
		fmt.Println("这种类型暂不支持处理:", t)
	}
}

func main() {
	// 此时无论什么类型的变量或值，都可以赋值给接口
	var i EmptyInterface
	v1 := "这是一个字符串"
	i = v1
	fmt.Println("此时空接口的值是:", i)

	v2 := 1000
	i = v2
	fmt.Println("此时空接口的值是:", i)

	//虽然空接口可以接收任何类型的值，但是有时候数据处理，还是希望接收的值是指定类型的，或者需要根据传递的值判断是哪种类型
	// 之后可以根据不同类型进行不同的数据处理
	// 判断类型可以直接使用 t.i(Type进行判断)i为接口变量，注意接口变量并非是被赋值的变量
	// 判断是否为字符串 // 这个类型可以是自己创建的新类型
	// s1 := i.(string)
	// fmt.Println("s1为：", s1) // 此时会触发panic，因为v2赋值的时候，接口类型已经变成了int类型
	// 可以使用ok字段防止panic
	s1, ok := i.(string)
	if ok {
		fmt.Printf("%s的类型为string\n", s1)
	} else {
		fmt.Println("类型不是字符串")
	}
	// 判断是否为int类型
	s2 := i.(int)
	fmt.Println("s2为:", s2)
	// 常用类型断言的方式:type switch
	getType("传递一个字符串")
	getType(10000)
	var nilInterface interface{}
	getType(nilInterface)
	getType(3.1415926)
}
