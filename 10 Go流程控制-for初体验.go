package main

import (
	"fmt"
	"time"
)

func main() {
	// counter := 0
	// // for 1-100
	// for num := 0; num < 100; num++ {
	// 	if num%2 == 0 {
	// 		// 说明是偶数
	// 		fmt.Println("发现一个偶数:", num)
	// 		counter++
	// 	}
	// 	time.Sleep(time.Second)
	// }

	// 判断是否是奇数
	num2 := 1
	for num2 < 100 {
		if num2%2 != 0 {
			// 奇数
			fmt.Println("发现奇数:", num2)
		}
		num2++
		time.Sleep(time.Second)
	}
}
