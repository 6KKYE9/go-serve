# go-serve

想临时起个服务、查个 IP、探个端口，还要装一堆东西？没必要。

把任意目录变成一个静态文件服务器，适合本地预览或在内网临时传文件。

```powershell
go run . -dir . -port 8080
go run . -dir C:\Users\ASUS\Pictures -port 9000
```

参数：

- `-dir` 要服务的目录（默认当前目录）
- `-port` 监听端口（默认 8080）

启动后访问 `http://localhost:<端口>/`，每个请求会在终端打印访问日志。没有鉴权也没有防护，别直接暴露到公网。
