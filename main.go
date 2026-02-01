package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"daily-repo-tool/internal/database"
	"daily-repo-tool/internal/server"
)

func main() {
	var port string
	flag.StringVar(&port, "port", "8080", "サーバーのポート番号")
	flag.StringVar(&port, "p", "8080", "サーバーのポート番号（短縮形）")
	flag.Parse()

	// データベース初期化
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("データベース初期化エラー: %v", err)
	}
	defer db.Close()

	// サーバー起動
	srv := server.NewServer(db)

	fmt.Println("=== 日報作成Webツール ===")
	fmt.Printf("ブラウザで http://localhost:%s を開いてください\n", port)
	fmt.Println()

	if err := srv.Start(port); err != nil {
		fmt.Fprintf(os.Stderr, "サーバー起動エラー: %v\n", err)
		os.Exit(1)
	}
}
