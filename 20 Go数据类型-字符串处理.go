package main

import (
	"fmt"
	"strings"
)

func main() {

	// 字符串的定义
	// `` ""
	// "\t \n" ``
	s1 := "\t\nxxxx\n"
	fmt.Println("双引号字符串:", s1)
	s2 := `\t\nxxxx\n`
	fmt.Println("反双引号字符串:", s2)
	s3 := `
床前明月光，
疑是地上霜，
举头望明月，
低头思故乡。
	`
	fmt.Println("s3:\n", s3)
	s4 := "dukuan"
	s5 := "dot"
	s4Length := len(s4)
	s5Length := len(s5)
	fmt.Println("s4Length =", s4Length)
	fmt.Println("s5Length =", s5Length)
	// 字符串的截取
	s6 := s4[0:2]
	fmt.Println("s4的前两位是:", s6)
	// 大小写转换
	fmt.Println("转成大写:", strings.ToUpper(s4))
	fmt.Println("首字母大写:", strings.Title(s4))
	fmt.Println("转成小写:", strings.ToLower(s4))
	// 字符串是否包含某个元素
	fmt.Println("查看字符串是否包含uk这个元素:", strings.Contains(s4, "uk"))
	fmt.Println("查看字符串是否包含任意一个字符:", strings.ContainsAny(s4, "uw"))
	// 忽略大小写进行比较
	s7 := "DUKUAN"
	fmt.Println("忽略大小写比较:", strings.EqualFold(s4, s7))
	// 判断字符串中某个元素有多少个
	s9 := "dukuan and dot is me, my age is 18"
	fmt.Println("u在字符串中出现了:", strings.Count(s9, "u"))
	s9Split := strings.Split(s9, " ")
	fmt.Println("使用逗号拆分字符串:", s9Split)
	fmt.Println("拆分后的切片的第一个数据:", s9Split[0])
	s9SplitAfter := strings.SplitAfter(s9, ",")
	fmt.Println("使用逗号拆分字符串, 并且保留逗号", s9SplitAfter)
	// 字符串拼接
	slice1 := []string{"dot", "balo", "du", "dukuan"}
	fmt.Println("拼接字符串:", strings.Join(slice1, " "))
	// 是否是某一个元素开头的
	s10 := "我是一个中国人，我非常热爱中国"
	fmt.Println("字符串以‘我’开头的:", strings.HasPrefix(s10, "我"))
	fmt.Println("字符串以 爱 结尾的:", strings.HasSuffix(s10, "爱"))
	// 重复字符串
	fmt.Println("打印5个我", strings.Repeat("我", 5))
	// 字符串替换
	s11 := "dsad3afd3rq3adawdwarq3a"
	fmt.Println("把3替换成dukuan", strings.ReplaceAll(s11, "3", "dukuan"))
	fmt.Println("把3替换成dukuan", strings.Replace(s11, "3", "dukuan", 1))

	// trim 去除某个字符串
	s12 := "  dukuan  ,  "
	fmt.Println(strings.Trim(s12, " "))
}
