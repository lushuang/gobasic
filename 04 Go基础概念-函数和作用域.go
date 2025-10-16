package main

import "fmt"

// 在func 之外可以定义一个全局的变量
var globelName string = "ddddddd"

// 不可以使用语法糖
// globelName2 := "dddddd"

// 定义一个函数，这个函数用来打印广告的内容
func printAd() {
	fmt.Println("广告1，内容xxxx")
	fmt.Println("广告2，内容aaaaa")
	fmt.Println("globelName = ", globelName)
}

func main() {
	printAd()
}
