# go-serve

极简静态文件 HTTP 服务，标准库实现，零依赖。把任意目录变成可访问的网页服务。

```powershell
go run . -dir . -port 8080
go run . -dir C:\Users\ASUS\Pictures -port 9000
```

参数：

- `-dir` 要服务的目录（默认当前目录）
- `-port` 监听端口（默认 8080）

启动后访问 `http://localhost:<port>/`，每个请求会在终端打印访问日志。仅用于本地/受信任网络，无鉴权、无防护，请勿直接暴露到公网。

```powershell
go build ./...
```
