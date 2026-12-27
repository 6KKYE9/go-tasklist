# go-tasklist

想随手记个待办，打开在线笔记先登录、再同步，步骤比事还多。

本地任务清单，零依赖，数据存 `~/.tasklist.json`，不依赖任何外部服务。

## 用法

```bash
go run . add 写周报            # 添加
go run . list                 # 列出全部，[x] 是已完成
go run . done 1               # 切换 #1 的完成状态
go run . rm 1                 # 删除
go run . clear                # 清掉所有已完成的
```

适合临时记点待办，关掉终端数据还在。多进程同时写有极小竞态，个人单机用够用了。
