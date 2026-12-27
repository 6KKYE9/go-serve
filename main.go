// go-serve：极简静态文件 HTTP 服务（标准库实现）。
// 用法：go run . [-dir .] [-port 8080]
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dir := flag.String("dir", ".", "要服务的目录")
	port := flag.Int("port", 8080, "监听端口")
	flag.Parse()

	info, err := os.Stat(*dir)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "目录不存在或不是目录: %s\n", *dir)
		os.Exit(1)
	}

	fs := http.FileServer(http.Dir(*dir))
	mux := http.NewServeMux()
	mux.Handle("/", loggingMiddleware(fs))

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("在 http://localhost%s 提供 %s 目录的内容（Ctrl+C 退出）\n", addr, *dir)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
