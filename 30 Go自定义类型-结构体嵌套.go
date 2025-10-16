package main

import "fmt"

// 当结构体比较复杂时，可以设置多个结构体，之后可以在某一个结构体的成员变量中设置另外一个结构体类型
// 或者多个结构体有相互依赖关系时，可以使用结构体嵌套

type Phone struct {
	Model string
	Price float64
}

type People struct {
	Name    string
	Sex     string
	Age     int
	Address string
	Mobile  Phone
}

// 定义个方法，比如打印People类型的变量的详细信息
func (p *People) getInfo() string {
	return fmt.Sprintf("您的详细信息如下:\n\t姓名:%s\n\t性别:%s\n\t年龄:%d\n\t住址:%s\n\t", p.Name, p.Sex, p.Age, p.Address)
}

// 定义第二个方法
// go语言使用大小写决定方法、变量等元素是否能被其他包访问
// 大写开头为公有元素，可以被其他包访问，小写开头为私有元素，只能被本包使用
func (p *People) Eat(food string) {
	fmt.Println("%s吃了:%s", p.Name, food)
}

// 定义一个Phone的方法
func (ph *Phone) call(name string) {
	fmt.Printf("打电话给:%s", name)
}

func main() {
	// 创建以后就可以像其他类型一样进行变量的定义
	var p People
	// 之后就可以通过p.xxx进行赋值 结构提名.成员名
	p.Name = "dukuan"
	p.Sex = "男"
	p.Age = 19
	p.Address = "北京"
	// 直接调用struct内的方法
	pInfo := p.getInfo()
	fmt.Println(pInfo)
	// 调用另外一个方法
	p.Eat("菠萝")

	// 假如有一个苹果手机
	ph := Phone{"iPhone 18 Pro Max", 9999.99}
	p.Mobile = ph
	fmt.Printf("%s拥有的手机是:%s,价格是:%f\n", p.Name, p.Mobile.Model, p.Mobile.Price)
	// 打电话给小明
	p.Mobile.call("小明")
}
