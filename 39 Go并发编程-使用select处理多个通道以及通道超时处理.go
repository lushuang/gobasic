package main

import (
	"fmt"
	"time"
)

// 做菜
func cookDish(chef, dishName string, c chan string) {
	fmt.Printf("厨师:%s正在做:%s\n", chef, dishName)
	time.Sleep(time.Second)
	// 做好菜放到管道里
	c <- dishName
}

func main() {
	// 定义两个chanenl去存不同的数据
	chef1 := make(chan string)
	chef2 := make(chan string)
	go cookDish("chef1", "烤鸭", chef1)
	go cookDish("chef2", "佛跳墙", chef2)

	// 等待获取数据
	// select 包含多个case语句，每个case语句用于接收某一个通道的数据
	select {
	case dish := <-chef1:
		fmt.Println("厨师chef1已经做好了:", dish)
	case dish := <-chef2:
		fmt.Println("厨师chef2已经做好了:", dish)
	case <-time.After(time.Second * 3):
		fmt.Println("你们做饭太慢了，我不吃了，拜拜")
	}
	close(chef1)
	close(chef2)
}
