package main

import "fmt"

func main() {
	fmt.Println("项目: {{.HelloText}}")
	fmt.Println("选项: {{.HelloSelect}}")
	fmt.Println("多选: {{.HelloCheckbox}}")
	// __GENDK_RENDER_HOOK__
}
