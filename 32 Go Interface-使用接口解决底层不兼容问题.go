package main

import "fmt"

// 定义通用的数据库接口
// 接口一般使用xxxer进行命名，一个方法就用方法名+er，两个方法就是两个方法驼峰式合并+er，三个以上就按照结构体就行
// 定义格式 type 接口名 interface {
//通用接口的方法 // 注意接口只用于定义规范，不执行且不被实例化
// 方法名(传参) 返回值
// 方法名() 返回值
// 方法名() 返回值
//}

type DBCommon interface {
	Insert(string) error
	Update(string) error
	Delete(string) error
}

// 定义结构体，主要结构体具有的方法、传参和返回值和接口都一样，即代表这个结构体实现了这个接口，接下来通过接口就可以调用不同结构体的方法
// 隐式声明
type DBConfig struct {
	User     string
	Password string
	Host     string
	Database string
}

type MySQL struct {
	config  DBConfig
	charset string
}

func (m *MySQL) Insert(data string) error {
	fmt.Println("插入数据库MySQL:", data)
	return nil
}

func (m *MySQL) Update(data string) error {
	fmt.Println("更新数据MySQL:", data)
	return nil
}

func (m *MySQL) Delete(data string) error {
	fmt.Println("删除数据MySQL:", data)
	return nil
}

type PostgreSQL struct {
	config DBConfig
	xxx    string
}

func (p *PostgreSQL) Insert(data string) error {
	fmt.Println("PostgreSQL插入数据不一样")
	fmt.Println("插入数据到PG", data)
	return nil
}

func (p *PostgreSQL) Update(data string) error {
	fmt.Println("PostgreSQL更新数据不一样")
	fmt.Println("更新PG数据:", data)
	return nil
}

func (p *PostgreSQL) Delete(data string) error {
	fmt.Println("PostgreSQL删除数据不一样")
	fmt.Println("从PG中删除数据:", data)
	return nil
}

func main() {
	dbConfig := DBConfig{"root", "111111", "127.0.0.1", "test"}
	// 假如之前我们使用的是MySQL
	// dbInstance := MySQL{
	// 	config:  dbConfig,
	// 	charset: "UTF-8",
	// }
	// // 使用接口执行SQL语句
	// // 声明接口变量
	// var db DBCommon
	// // 将实例化的结构体赋值给接口
	// db = &dbInstance
	// db.Insert("xxx")

	// 如果改为pg，只需要重新实例化即可
	dbInstance := PostgreSQL{
		xxx:    "xxx",
		config: dbConfig,
	}
	// 使用接口执行sql语句
	// 声明接口变量
	var db DBCommon
	// 将实例化的结构体赋值给接口
	db = &dbInstance
	_ = db.Insert("xxx")
}
