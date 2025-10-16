package main

import (
	"fmt"
)

func main() {
	// 数组：一组既有相同类型并且长度固定的一个数据集合
	// 使用场景：班级 三位老师
	// var 数组名 = [数组长度]数组类型{数组的数据}
	var teacherNameArray = [3]string{"老师一", "老师二", "老师三"}
	fmt.Println(teacherNameArray)
	teacherAgeArray := [3]int{20, 25, 19}
	fmt.Println(teacherAgeArray)
	fmt.Println("第一位老师的名字是:", teacherNameArray[0], "年龄是:", teacherAgeArray[0])
	fmt.Println("第二位老师的名字是:", teacherNameArray[1], "年龄是:", teacherAgeArray[1])
	fmt.Println("第三位老师的名字是:", teacherNameArray[2], "年龄是:", teacherAgeArray[2])
	// 获取单个元素的格式：数组名称[下标],下标是从0开始
	// 修改数据：数组名[下标]=xxx
	teacherNameArray[2] = "lushuang"
	fmt.Println("修改后的数据是:", teacherNameArray)
	// teacherNameArray[3] = "dukuan" // 数组的长度是不能修改的
	fmt.Println("数组的长度是:", len(teacherNameArray))
	for i := 0; i < len(teacherNameArray); i++ {
		fmt.Printf("第%d位老师的名字是:%s\n", i, teacherNameArray[i])
	}
	// range ---> 推荐
	for k, v := range teacherNameArray {
		fmt.Printf("第%d位老师的名字是:%s\n", k+1, v)
	}
	// 自动推断长度
	array3 := [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println("array3的长度是:", len(array3))
}
