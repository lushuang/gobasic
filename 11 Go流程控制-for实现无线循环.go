package main

import (
	"fmt"
)

func main() {
	// 每十秒执行一次代码
	// for {
	// 	timeNow := time.Now()
	// 	fmt.Println("当前时间是：", timeNow.Format("2006-01-02 15:04:05"))
	// 	time.Sleep(time.Second)
	// }
	// break continue
	// break:终止循环
	// continue:终止本次循环继续下一次循环
	// for i := 0; i < 100; i++ {
	// 	if i == 88 {
	// 		fmt.Println("我找到了88")
	// 		break
	// 	}
	// 	fmt.Println("现在的数值是:", i)
	// }

	for i := 0; i < 100; i++ {
		if i == 88 {
			fmt.Println("我找到了88")
			continue
		}
		fmt.Println("现在的数值是:", i)
	}
}
