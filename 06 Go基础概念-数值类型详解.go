package main

import (
	"fmt"
	"math"
	"reflect"
)

func main() {
	// 数值类型：int int8 int16 int32 int64 uint
	// int: 正负数 uint: 不带符号的数字
	defaultIntType := -1
	fmt.Println("默认的数值类型是:", reflect.TypeOf(defaultIntType))
	// int和操作系统是有关系的
	// 64位的默认int类型是int64, 32位默认是int32
	var int64Num int64 = 1
	fmt.Println("int64Num的数值类型是:", reflect.TypeOf(int64Num))
	var uintNum uint = 0
	fmt.Println("uint的数值类型是:", reflect.TypeOf(uintNum))
	fmt.Println("int的取值范围是:", math.MinInt, math.MaxInt)
	fmt.Println("uint的取值范围是:", uint(math.MaxUint))
	fmt.Println(18446744073709551615 > 9223372036854775807)
	// float float32和float64
	var floatNum1 float64 = 3.14
	var floatNum2 float32 = 3.15
	fmt.Println(floatNum1, floatNum2)
	floatSum := floatNum1 + float64(floatNum2)
	fmt.Println("floatSum =", floatSum)

}
