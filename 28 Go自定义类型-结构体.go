package main

import "fmt"

// 想象一种情况，假如我们需要一个人的信息，这个人有姓名，性别，年龄，手机号，身份证号，家庭住址等，我们该怎么办？
// ID，姓名，性别，年龄，手机号，身份证号，家庭住址：int,string,string,int,int,int,string
// 这个时候，如果自定义一个类型，比如这个类型就是People，然后他有这么多属性，我们直接传递值是不是就可以
// 这个问题就可以用go语言的结构体解决
// 结构体是由一个或多个不同类型或相同类型的数据组成的数据集合，通过自定义结构体创建的变量，可以存储不通类型的数据字段。
// 结构体再程序开发时，用途非常广泛，不仅可以提高代码的模块化程度，还可以实现复杂数据结构的创建、修改、传递等

// 定义一个结构体
type People struct {
	Name    string // 结构体具有的属性 属性名 类型
	Sex     string
	Age     int
	Address string
}

func main() {
	// 创建以后就可以像其他类型一个进行变量的定义
	var p People
	// 之后就可以通过p.xxx进行赋值 结构体.成员名
	p.Name = "dukuan"
	p.Sex = "男"
	p.Age = 20
	p.Address = "北京"
	fmt.Printf("定义的数据是:%v, 姓名是:%s\n", p, p.Name)

	// 也可以在定义变量时直接赋值
	var p2 People = People{"lushuang", "男", 18, "北京"}
	fmt.Printf("定义的数据是:%v,姓名是:%s\n", p2, p2.Name)

	// 使用语法糖赋值
	p3 := People{"LS", "男", 19, "深圳"}
	fmt.Printf("定义的数据是:%v,姓名是:%s\n", p3, p3.Name)

	// 结构体可以直接赋值
	p = p3
	fmt.Printf("复制后的数据是:%v,姓名是:%s\n", p, p.Name)

	// 结构体也可以判断是否相等
	fmt.Println("p2和p3是否相等:", p2 == p3)
}
