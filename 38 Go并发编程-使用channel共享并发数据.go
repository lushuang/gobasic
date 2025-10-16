package main

import (
	"fmt"
	"time"
)

// 做包子
func makeBuns(filling string, buns chan string) {
	fmt.Printf("开始做%s馅的包子\n", filling)
	// 1. 剁馅
	fmt.Printf("开始剁%s馅……\n", filling)
	// 2. 擀皮
	fmt.Printf("开始擀皮\n")
	time.Sleep(time.Second)
	// 3. 包包子
	fmt.Printf("开始包%s馅的包子……\n", filling)
	// 4. 蒸
	fmt.Printf("开始蒸%s馅的包子……\n", filling)
	// 5. 蒸好了
	time.Sleep(time.Second)
	fmt.Printf("%s馅的包子已经蒸好了,可以上菜了,蒸好的时间是:%s\n", filling, time.Now().Format("2006-01-02 15:04:05"))
	// 6. 上菜
	// 在这个位置把蒸好的包子放到通道内
	buns <- filling
	fmt.Printf("%s馅的包子已经放到了上菜区,放置时间是:%s\n", filling, time.Now().Format("2006-01-02 15:04:05"))
}

// 上菜的函数
func waiter(buns chan string) {
	// 把蒸好的包子拿出来上菜
	bun := <-buns
	fmt.Printf("上菜:%s, 上菜时间:%s\n", bun, time.Now().Format("2006-01-02 15:04:05"))
}

func main() {
	// go的通道，也是一种类型，channel1 := make(chan 类型)就声明一个通道
	// 发送数据: channel1 <- "数据1"
	// 取数据: data1 := <- channel1
	// 定义一个蒸好的包子通道
	buns := make(chan string, 5)
	defer close(buns)
	// go: goroutine并发处理, go 代码语句
	// 协程: 2KB, 线程: 8MB
	// 不需要关心协程的底层逻辑、内存管理以及垃圾回收
	// 做包子
	fillings := []string{"韭菜", "鸡蛋", "西葫芦"}
	startTime := time.Now()
	for _, v := range fillings {
		// 包
		go makeBuns(v, buns) // 它的时间会缩短吗？
		// 主程序创建了协程以后，并不会等待所有的协程执行成功，需要主程序等待协程处理完成之后在去退出主程序
	}
	for i := 0; i < len(fillings); i++ {
		// 在这里直接去包包子
		// 把蒸好的包子拿出来去上菜
		time.Sleep(time.Second * 3)
		bun := <-buns // 如果管道内没有数据就会一直在此处阻塞，直到取到数据为止
		fmt.Printf("上菜:%s, 上菜时间:%s\n", bun, time.Now().Format("2006-01-02 15:04:05"))
	}
	cost := time.Since(startTime)
	fmt.Println("共耗费的时间:", cost)
}
