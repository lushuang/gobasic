package main

import "fmt"

func printPrice(weather string) {
	defaultPrice := 10
	// if 表达式 {代码块} else {代码块}
	// if 表达式 {代码块} else if 表达式 {代码块} else {代码块}
	if weather == "sunny" {
		// 成立的话就执行下面的代码
		fmt.Println("今天是晴天，雨伞的价格是：", defaultPrice)
	} else if weather == "rainning" {
		fmt.Println("今天下雨, 雨伞的价格是：", defaultPrice+10)
	} else {
		fmt.Println("既不是晴天，也不下雨，雨伞的价格是：", defaultPrice+5)
	}
}

func main() {
	printPrice("sunny")
	printPrice("rainning")
	printPrice("")
}
