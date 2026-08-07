package main

import (
	"fmt"
	"strconv"
	"strings"
)

// 把多个参数拼成一个标题，空格隔开
func joinArgs(args []string) string {
	return strings.Join(args, " ")
}

// 从参数里解析出任务 id，解析不出就提示并返回 0
func parseID(args []string) int {
	if len(args) == 0 {
		fmt.Println("要给个任务 id")
		return 0
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Println("id 得是个数字")
		return 0
	}
	return id
}
