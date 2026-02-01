package models

import (
	"time"
)

// WorkLocation 作業場所の種類
type WorkLocation string

const (
	WorkLocationOffice   WorkLocation = "office"   // オフィス
	WorkLocationRemote   WorkLocation = "remote"   // 在宅
	WorkLocationOutgoing WorkLocation = "outgoing" // 外出
)

// ReportStatus 日報の状態
type ReportStatus string

const (
	ReportStatusDraft   ReportStatus = "draft"   // 一時保存
	ReportStatusSubmitted ReportStatus = "submitted" // 提出済み
)

// Report 日報モデル
type Report struct {
	ID                int64         `json:"id" db:"id"`
	Date              string        `json:"date" db:"date"` // YYYY-MM-DD形式
	WorkLocation      WorkLocation  `json:"work_location" db:"work_location"`
	Name              string        `json:"name" db:"name"`
	TodayGoals        string        `json:"today_goals" db:"today_goals"`           // 今日の目標(ToDoタスク)
	TodayWork         string        `json:"today_work" db:"today_work"`             // 今日実施した業務内容
	NextDayCarryOver  string        `json:"next_day_carry_over" db:"next_day_carry_over"` // 翌営業日の持ち越し事項
	PreviousDayIssues string        `json:"previous_day_issues" db:"previous_day_issues"` // 前日の課題（自動引継ぎ）
	Status            ReportStatus  `json:"status" db:"status"`
	CreatedAt         time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at" db:"updated_at"`
	SubmittedAt       *time.Time    `json:"submitted_at" db:"submitted_at"` // 提出日時（NULL可能）
}
