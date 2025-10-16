package main

import "fmt"

// 需要用PPT讲解什么是接口，以及为什么要用接口

// 假设我们开发程序，需要连接数据库，最初的时候使用的是MySQL数据库，驱动是gorm，如果没使用接口，可能是如下使用方式
// 1 创建数据库结构体，这一块可能是通用的
type DBConfig struct {
	User     string
	Password string
	Host     string
	Database string
}

func main() {
	// 生成数据库实例
	db := DBConfig{"root", "123456", "127.0.0.1", "user"}
	fmt.Println("数据库配置信息:", db)
	// 插入数据
	fmt.Println("在MySQL中插入数据库: db.row('insert into xxx')")
	// 这样的语法有很多位置使用，并且可能会用到很多地方，比如此时需要把MySQL换成PG，会发生什么

	// 换成PG后
	dbPg := DBConfig{"root", "111111", "127.0.0.1", "user"}
	fmt.Println("pgsql数据库配置信息:", dbPg)
	// 插入数据库
	fmt.Println("在PG中插入数据库:db.QueryRow('insert into xxx')")
	// 如果更换为pg，需要把row改成query，如果不是使用原生的SQL，需要更改的地方更多，无论是修改还是测试，工作压力会非常大
	// 就是相同的驱动，也有可能因为不同版本的问题，导致语法需要升级，诸如此类的问题，所以需要进行一层封装
	// 此时可以使用接口很好的解决这个问题
}
