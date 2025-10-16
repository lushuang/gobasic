package main

import "fmt"

func main() {
	var s = []int{12, 2345, 45, 55, 33, 77, 100, 1990}
	fmt.Println("最初的数据是:", s)
	fmt.Println("切片s前四位数据是:", s[:4])
	fmt.Println("切片s前四位数据是:", s[0:4])
	fmt.Println("切片s 3-4位数据是:", s[2:4])
	fmt.Println("切片s从第5个开始的数据是:", s[4:])

	// 删除一个元素
	// s = s[1:]
	// fmt.Println("删除一个元素:", s)
	// s = s[0 : len(s)-1]
	// fmt.Println("删除最后一个元素:", s)
	s = append(s[0:3], s[4:]...)
	fmt.Println("删除55后的数据:", s)
}
