package main

import (
	"errors"
	"fmt"
)

// 实现数据库连接
func connectionDatabase(address string, port int) (string, error) {
	if address == "" || port == 0 {
		return "", errors.New("数据库地址或端口不能为空")
	} else {
		return "数据库连接成功", nil
	}
}

// 返回给前端
func returnDataToFrontend(msg string) {
	fmt.Println("返回给前端的数据是:", msg)
}

func main() {
	// 1 关闭连接池
	// 2 关闭文件句柄
	// 3 记录一些异常日志
	// defer: 是go语言中的一种延迟调用机制，defer里面的内容可以在函数return之前或者程序panic之前执行
	// 一般用于资源回收和数据返回，defer也可以用于异常时的恢复
	// defer 可以有多个，采用先进后出机制
	// 打开一个文件
	// defer 去关闭这个文件
	msg := "返回前端的数据"
	defer returnDataToFrontend("1")
	defer returnDataToFrontend("2")
	defer returnDataToFrontend("3")
	defer returnDataToFrontend("4")
	defer returnDataToFrontend("5")
	defer returnDataToFrontend("123")
	_, err := connectionDatabase("", 0)
	if err != nil {
		fmt.Println(err)
		panic(err)
	} else {
		fmt.Println("数据库连接成功")
	}
	returnDataToFrontend(msg) // 不会真正被执行
}
