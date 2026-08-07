package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		return
	}
	cmd := args[0]
	rest := args[1:]

	store, err := openStore("")
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开存储失败:", err)
		os.Exit(1)
	}

	switch cmd {
	case "add":
		if len(rest) == 0 {
			fmt.Println("用法: tasklist add <标题>")
			return
		}
		t, err := store.Add(joinArgs(rest))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Printf("已添加 #%d %s\n", t.ID, t.Title)
	case "list", "ls":
		tasks, err := store.List()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		sortByCreated(tasks)
		if len(tasks) == 0 {
			fmt.Println("还没有任务，用 add 加一个")
			return
		}
		for _, t := range tasks {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Printf("[%s] %d  %s\n", mark, t.ID, t.Title)
		}
	case "done":
		id := parseID(rest)
		if id == 0 {
			return
		}
		if err := store.Toggle(id); err != nil {
			fmt.Fprintln(os.Stderr, "找不到这个任务:", id)
			return
		}
		fmt.Printf("已切换 #%d 状态\n", id)
	case "rm", "del":
		id := parseID(rest)
		if id == 0 {
			return
		}
		if err := store.Remove(id); err != nil {
			fmt.Fprintln(os.Stderr, "找不到这个任务:", id)
			return
		}
		fmt.Printf("已删除 #%d\n", id)
	case "clear":
		n, err := store.ClearDone()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Printf("清掉 %d 个已完成任务\n", n)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Println("不认识子命令:", cmd)
		usage()
	}
}

func usage() {
	fmt.Println("go-tasklist 本地任务清单")
	fmt.Println("子命令:")
	fmt.Println("  add <标题>     添加任务")
	fmt.Println("  list           列出全部（[x] 表示完成）")
	fmt.Println("  done <id>      切换完成状态")
	fmt.Println("  rm <id>        删除任务")
	fmt.Println("  clear          清除所有已完成的")
}
