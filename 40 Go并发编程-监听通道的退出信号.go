package main

import (
	"fmt"
	"time"
)

// 定义拧螺丝函数
func screw(c chan int) {
	i := 1
	for {
		fmt.Printf("正在拧第%d个螺丝\n", i)
		c <- i
		i++
		time.Sleep(time.Second)
	}
}

func main() {
	// 定义一个拧螺丝的通道
	screwChan := make(chan int, 100)
	// 定义一个关闭通道的通道
	stop := make(chan bool)
	go screw(screwChan)
	go func() {
		time.Sleep(time.Second * 20)
		fmt.Println("下班了，走啦，不干了")
		stop <- true
	}()

	for {
		select {
		case <-stop:
			// 说明我们的倒计时已经到了，并且往stop这个通道内发送了true数据
			fmt.Println("下班了，不弄了")
			return
		case s := <-screwChan:
			fmt.Printf("第%d个螺丝已完成\n", s)
		}
	}
}
