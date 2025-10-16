package main

import (
	"fmt"
	"reflect"
	"strconv"
)

func main() {

	s1 := "1"
	b1, err := strconv.ParseBool(s1)
	if err != nil {
		fmt.Println("转换失败")
	} else {
		fmt.Println(b1)
	}

	s := "80"
	i, _ := strconv.ParseInt(s, 10, 64)
	fmt.Println("转换后的数值:", i)
	fmt.Println("转换后的数据类型:", reflect.TypeOf(i))
}
