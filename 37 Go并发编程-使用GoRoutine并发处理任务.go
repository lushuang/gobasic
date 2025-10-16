package main

import (
	"fmt"
	"time"
)

// 做包子的函数
func makeBuns(filling string) {
	startTime := time.Now()
	fmt.Printf("%s馅开始的时间:%s\n", filling, startTime)
	fmt.Printf("开始做%s馅的包子\n", filling)
	// 1 剁馅
	fmt.Printf("开始剁%s馅……\n", filling)
	// 2 擀皮
	fmt.Println("开始擀皮")
	time.Sleep(time.Second)
	// 3 包包子
	fmt.Printf("开始包%s馅的包子……\n", filling)
	// 4 蒸
	fmt.Printf("开始蒸%s馅的包子……\n", filling)
	cost := time.Since(startTime)
	fmt.Printf("%s馅的包子共消费的时间是:%s\n", filling, cost)
}

func main() {
	// go: goroutine并发处理, go 代码语句
	// 协程:2kB 线程：8MB
	// 不需要关心协程的底层逻辑、内存管理以及垃圾回收
	// 做包子

	fillings := []string{"韭菜", "鸡蛋", "西葫芦"}
	startTime := time.Now()
	fmt.Println("startTime:", startTime)
	for _, v := range fillings {
		// 包
		go makeBuns(v)
		// 主程序创建了协程以后，并不会等待所有的协程执行成功，需要主程序等待协程处理完成之后再去退出主程序
	}
	cost := time.Since(startTime)
	fmt.Println("共耗费的时间:", cost)
	time.Sleep(time.Second * 3) // 开发不能使用time.Sleep去等待
}
