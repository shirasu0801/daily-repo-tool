package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const dbFileName = "daily_reports.db"

// InitDB データベースを初期化
func InitDB() (*sql.DB, error) {
	// データベースファイルのパスを取得
	dbPath := filepath.Join(".", dbFileName)

	// データベースに接続
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("データベース接続エラー: %w", err)
	}

	// 接続テスト
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("データベース接続テストエラー: %w", err)
	}

	// テーブル作成
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("テーブル作成エラー: %w", err)
	}

	return db, nil
}

// createTables テーブルを作成
func createTables(db *sql.DB) error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS reports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT NOT NULL,
		work_location TEXT NOT NULL,
		name TEXT NOT NULL,
		today_goals TEXT,
		today_work TEXT,
		next_day_carry_over TEXT,
		previous_day_issues TEXT,
		status TEXT NOT NULL DEFAULT 'draft',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		submitted_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_reports_date ON reports(date);
	CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status);
	CREATE INDEX IF NOT EXISTS idx_reports_name ON reports(name);
	`

	_, err := db.Exec(createTableSQL)
	return err
}

// GetDBPath データベースファイルのパスを取得
func GetDBPath() string {
	return filepath.Join(".", dbFileName)
}

// CleanupDB テスト用：データベースファイルを削除
func CleanupDB() error {
	dbPath := GetDBPath()
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil // ファイルが存在しない場合はエラーにしない
	}
	return os.Remove(dbPath)
}
