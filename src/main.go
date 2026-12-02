package main

import "fmt"

// 提示：右键代码并选择“运行”，或者点击行号旁的运行图标来执行程序。
func main() {
	// 提示：将光标放到带下划线的代码上，查看 GoLand 给出的修复建议。
	s := "gopher"
	fmt.Printf("Hello and welcome, %s!\n", s)

	for i := 1; i <= 5; i++ {
		// 提示：右键代码并选择“调试”即可开始调试。
		fmt.Println("i =", 100/i)
	}
}
