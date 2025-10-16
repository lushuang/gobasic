package main

import "fmt"

// 结构体可以理解为一个自定义的类型，我们可以给自定义的类型创建各种各样的方法（功能），就像原生的类型一样，也有很多方法，可以对数据做不同的处理
// 比如定义一个People类型，可以有吃饭，获取详情以及工作等功能
// 一个经典的案例，定义一个机器人类型，机器人有很多功能比如开机、关机、升级、走路等等
// 这些功能叫方法

type People struct {
	Name    string
	Sex     string
	Age     int
	Address string
}

// 定义一个方法，比如打印People类型的变量的详细信息
func (p *People) getInfo() string {
	return fmt.Sprintf("您的信息如下：\n\t姓名:%s\n\t性别:%s\n\t,年龄:%d\n\t,住址:%s\n", p.Name, p.Sex, p.Age, p.Address)
}

// 定义第二个方法
// go语言使用大小写决定方法、变量等元素是否能被其他包访问
// 大写开头为公有元素，可以被其他包访问，小写开头为私有元素，只能被本包使用
func (p *People) Eat(food string) {
	fmt.Printf("%s吃了:%s", p.Name, food)
}

func main() {

	// 创建以后就可以像其他类型一样进行变量的定义
	var p People
	// 之后可以通过p.xxx进行赋值，结构体名.成员名
	p.Name = "dukuan"
	p.Sex = "男"
	p.Age = 19
	p.Address = "北京市"
	// 直接调用struct内的方法
	pInfo := p.getInfo()
	fmt.Println(pInfo)
	// 调用另外一个方法
	p.Eat("菠萝")
}
