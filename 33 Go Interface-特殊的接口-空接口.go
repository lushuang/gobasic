package main

import "fmt"

// 接口虽然可以规定一些方法，作为项目开发的蓝图。
// 但是也有一些特殊的接口，它不会定义任何方法，所以无论定义什么样的结构体，无论结构体具有什么方法，都实现了空接口，所以空接口可以接收任何传递的值
// 定义一个空接口
type EmptyInterface interface{}

// 空接口用途
// 定义一个函数，该函数有一个值，这个值的类型不确定，可以把类型定义为空接口
func printVar(s interface{}) {
	fmt.Println("我接收任何类型的值，并打印:", s)
}

func main() {
	// 此时无论是什么类型的变量或值，都可以赋值给接口
	var i EmptyInterface
	v1 := "这个是一个字符串"
	i = v1
	fmt.Println("此时空接口的值是:", i)

	v2 := 7788
	i = v2
	fmt.Println("此时空接口的值是:", i)
	// 这么看似乎没有什么用途

	printVar(988998789)
	printVar("字符串也可以")
	// 也可以这么定义
	// var i2 interface{}
	// 还有一种情况，我想要存储一个人的联系方式，可能是手机号(int)，也可能是做记号(010-54545444)
	contacts := make(map[string]interface{})
	contacts["Dot"] = 131111111
	contacts["Dukuan"] = "010-111111111"
	for k, v := range contacts {
		fmt.Printf("%s的联系方式是:%v\n", k, v)
	}
}
