package main

import (
	"fmt"
)

func printPrice(weather string) {
	defaultPrice := 10
	switch weather {
	case "lightRain":
		fmt.Println("下小雨了，雨伞的价格是：", defaultPrice+5)
	case "heavyRain":
		fmt.Println("下大雨了，雨伞的价格是：", defaultPrice+50)
	case "rainStorm":
		fmt.Println("下暴雨了，雨伞的价格是：", defaultPrice+100)
	case "snowing", "sunny":
		fmt.Println("下雪天或晴天，雨伞的价格是：", defaultPrice+10)
	default:
		fmt.Println("不知道是什么天气，雨伞的价格是：", defaultPrice)
	}
}

func main() {
	printPrice("rainStorm")
}
