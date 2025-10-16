package main

import "fmt"

func main() {
	fmt.Println("Hello World, Hello Go")
	fmt.Println("还可以打印中文")
	fmt.Print("使用print方法1") // 直接打印不进行换行
	fmt.Print("使用print方法2") // 直接打印不进行换行
	fmt.Println()
	// // 格式化进行打印，%s
	fmt.Printf("我们可以打印一个别的地方，传递过来的值:%s,这个值可以用占位，然后打印\n", "这是我想打印的内容")
	fmt.Println("还可以打印：", "中文")
	fmtEnv := fmt.Sprintf("拼接字符串：%s, 和这个字符串：%s, 以及一个数字：%d", "s1", "s2", 10000)
	fmt.Println("拼接后的字符串是：", fmtEnv)
	fmt.Println(3.141592653)
}
