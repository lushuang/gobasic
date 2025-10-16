package main

import (
	"fmt"
	"reflect"
)

func main() {

	// 在go语言中定义变量
	// 第一种方法：var:关键字，name:变量名，string:变量类型
	var name string = "Golang"
	fmt.Println("name =", name)
	var name2 string
	name2 = "Go"
	fmt.Println("name2 =", name2)
	var name3, name4 string = "name3", "name4"
	fmt.Println(name3, name4)
	var (
		name5 string = "name005"
		name6 int
	)
	fmt.Println(name5, name6)
	// 第二种方法，使用语法糖进行声明变量
	b := true
	f := 3.141592653
	fmt.Println(b, f)
	b2 := false
	b = b2
	fmt.Println(b, b2)
	// 如何确定一个变量的类型?
	// reflect
	name2Type := reflect.TypeOf(name2)
	fmt.Println("name2的类型是:", name2Type)
	fmt.Println("f的类型是:", reflect.TypeOf(f))
	// 定义一个常量
	// 关键字 const
	const c1, c2, c3 = 1, 2, 3
	// 可以更改常量的值吗
	// c1 = 100
	fmt.Println("常量的值是：", c1, c2, c3)
}
