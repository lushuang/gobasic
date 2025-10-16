package main

import "fmt"

type Animal interface {
	Eat()
	Sleep()
}

type Animal2 interface {
	Eat()
	Sleep()
}

type Dog interface {
	Animal
	Animal2
}

type Cat interface {
	Animal
}

type Generic interface {
	Login()
	Logout()
}

type VIP interface {
	ConsulTation()
}

type User interface {
	Generic
}

type VIPUser interface {
	Generic
	VIP
}

type UserImpl struct {
	Name string
}

func (u UserImpl) Login() {
	fmt.Println("用户已登录:", u.Name)
}

func (u UserImpl) Logout() {
	fmt.Println("用户已退出:", u.Name)
}

type VIPUserImpl struct {
	Name string
}

func (u VIPUserImpl) Login() {
	fmt.Println("VIP用户已登录:", u.Name)
}

func (u VIPUserImpl) Logout() {
	fmt.Println("VIP用户已退出:", u.Name)
}

func (u VIPUserImpl) ConsulTation() {
	fmt.Println("VIP用户可以进行咨询:", u.Name)
}

func main() {
	// 提高代码的复用性
	// 实现接口隔离
	// 简化接口使用
	// 1. 先从数据库查询这个用户是不是VIP用户
	// 2. 声明为VIPUser interface
	// 3. 声明为User interface
	var userInterface User
	var u UserImpl
	u.Name = "dukuan"
	userInterface = u
	userInterface.Login()

	var vipUserInterface VIPUser
	var vipUser VIPUserImpl
	vipUser.Name = "dot"
	vipUserInterface = vipUser
	vipUserInterface.Login()
	vipUserInterface.ConsulTation()
}
