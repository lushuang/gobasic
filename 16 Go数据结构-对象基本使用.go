package main

import "fmt"

func main() {

	// var teacherNameArray = [3]string{"老师一", "老师二", "老十三"}
	// teacherAgeArray := [3]int{19, 26, 30}
	// teacherAge := make(map[keyType]valueType)
	teacherAge := make(map[string]int)
	fmt.Println("对象的初始化值:", teacherAge)
	teacherAge["老师一"] = 19
	teacherAge["老师二"] = 26
	teacherAge["老师三"] = 30
	fmt.Println("赋值后的值", teacherAge)

	// 在声明变量的时候直接进行赋值操作
	teacherAge2 := map[string]int{
		"ls":       28,
		"lushuang": 20,
	}
	fmt.Println("teacherAge2 =", teacherAge2)
	// 使用var赋值
	var teacherAddress map[string]string
	teacherAddress = make(map[string]string, 0)
	teacherAddress["lushuang"] = "北京市"
	teacherAddress["ls"] = "洛杉矶"
	fmt.Println("teacherAddress =", teacherAddress)
	fmt.Println("查询lushuang老师的地址:", teacherAddress["lushuang"])
	// 查询值 for
	for k, v := range teacherAddress {
		fmt.Printf("老师:%s, 地址:%s\n", k, v)
	}
	fmt.Println("获取一个不存在的值:", teacherAddress["dfdfd"])
	searchName := "lushuang"
	address, ok := teacherAddress[searchName]
	if ok {
		fmt.Printf("能查到%s的地址:%s\n", searchName, address)
	} else {
		fmt.Println("不能查看到:", searchName)
	}
	// 修改值
	teacherAddress["lushuang"] = "深圳"
	fmt.Println("修改后的值:", teacherAddress)
	// 删除值
	delete(teacherAddress, "ls")
	fmt.Println("删除后的map:", teacherAddress)
}
