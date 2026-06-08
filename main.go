package main

import (
	"fmt"
	"os"
	"os/signal"

	"castle-mystery/internal/server"
)

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║     🏰 古 堡 疑 案 — 雨夜凶杀      ║")
	fmt.Println("║     浏览器中将打开游戏界面          ║")
	fmt.Println("║     按 Ctrl+C 退出                  ║")
	fmt.Println("╚══════════════════════════════════════╝")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	go func() {
		if err := server.Start(8080); err != nil {
			fmt.Printf("服务器错误: %v\n", err)
		}
	}()

	<-sig
	fmt.Println("\n游戏结束。")
}
