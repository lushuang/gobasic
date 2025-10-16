package main

import (
	"fmt"
	"unsafe"
)

func main() {
	var s1 = []int{1, 2, 3, 4, 5}
	fmt.Println("s1 =", s1)
	// 引用类型 值类型
	// 深拷贝 和 浅拷贝
	ss1 := "dk"
	ss2 := ss1
	fmt.Println("ss1和ss2:", ss1, ss2)
	slice1 := []int{1, 2, 3, 4, 5}
	slice2 := slice1 // 浅拷贝
	fmt.Println("slice1 =", slice1)
	fmt.Println("slice2 =", slice2)
	slice2[1] = 99
	fmt.Println("修改后slice1 =", slice1)
	fmt.Println("修改后slice2 =", slice2)
	var slice3 []int
	slice3 = make([]int, len(slice1), cap(slice1))
	copy(slice3, slice1)
	fmt.Println("slice3 =", slice3)
	slice3[1] = 100
	fmt.Println("修改后slice1 =", slice1)
	fmt.Println("修改后slice2 =", slice2)
	fmt.Println("修改后slice3 =", slice3)

	// 打印某个值的内存地址
	fmt.Println("slice1的内存地址:", unsafe.Pointer(&slice1))
	fmt.Println("slice2的内存地址:", unsafe.Pointer(&slice2))
	fmt.Println("slice3的内存地址:", unsafe.Pointer(&slice3))
	fmt.Println("slice1的第一个元素的内存地址:", unsafe.Pointer(&slice1[0]))
	fmt.Println("slice2的第一个元素的内存地址:", unsafe.Pointer(&slice2[0]))
	fmt.Println("slice3的第一个元素的内存地址:", unsafe.Pointer(&slice3[0]))
}
