package main

import (
	"errors"
	"fmt"
	"os"
)

// 定义一个函数用来实现除法
func division(i1, i2 float64) (result float64, err error) {
	fmt.Println("需要计算的数字是:", i1, i2)
	if i2 == 0 {
		return 0, errors.New("除数不能为0")
	} else {
		res := i1 / i2
		return res, nil
	}
}

func main() {
	// go 错误定义为一种类型, err = ccc
	// 像使用其他类型变量一样，去处理我们的错误
	// go打开一个本地文件
	// 1 打开这个文件 文件不存在 没有权限
	// 2 写入内容/读取内容
	// f, err := ioutil.ReadFile("./23 Go函数理解-递归函数.go")
	f, err := os.ReadFile("./23 Go函数理解-递归函数.go")
	if err != nil {
		fmt.Println("读取文件内容失败:", err.Error())
	} else {
		fmt.Println(string(f))
	}

	// 自定义err
	err1 := errors.New("这是一个自定义错误")
	fmt.Println(err1)

	err2 := fmt.Errorf("这是一个自定义错误:%s,它是使用fmt生成的", "这是错误内容")
	fmt.Println(err2)
	fmt.Println(err2.Error())

	res, err := division(2, 100)
	if err != nil {
		fmt.Println("计算错误:", err.Error())
	} else {
		fmt.Println("计算结果:", res)
	}
}
