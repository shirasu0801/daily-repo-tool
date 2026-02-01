package database

import (
	"database/sql"
	"fmt"
	"time"

	"daily-repo-tool/internal/models"
)

// ReportRepository 日報リポジトリ
type ReportRepository struct {
	db *sql.DB
}

// NewReportRepository 新しいリポジトリを作成
func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

// CreateOrUpdate 日報を作成または更新（一時保存）
func (r *ReportRepository) CreateOrUpdate(report *models.Report) error {
	// 同じ日付・同じ名前の日報が存在するかチェック
	var existingID int64
	err := r.db.QueryRow(
		"SELECT id FROM reports WHERE date = ? AND name = ?",
		report.Date, report.Name,
	).Scan(&existingID)

	if err == sql.ErrNoRows {
		// 新規作成
		result, err := r.db.Exec(`
			INSERT INTO reports (
				date, work_location, name, today_goals, today_work,
				next_day_carry_over, previous_day_issues, status, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, report.Date, report.WorkLocation, report.Name, report.TodayGoals,
			report.TodayWork, report.NextDayCarryOver, report.PreviousDayIssues,
			report.Status, time.Now())

		if err != nil {
			return fmt.Errorf("日報作成エラー: %w", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("ID取得エラー: %w", err)
		}
		report.ID = id
		return nil
	} else if err != nil {
		return fmt.Errorf("日報検索エラー: %w", err)
	}

	// 更新（提出済みの場合は更新しない）
	var currentStatus string
	err = r.db.QueryRow(
		"SELECT status FROM reports WHERE id = ?", existingID,
	).Scan(&currentStatus)
	if err != nil {
		return fmt.Errorf("ステータス取得エラー: %w", err)
	}

	if currentStatus == string(models.ReportStatusSubmitted) {
		return fmt.Errorf("提出済みの日報は更新できません")
	}

	// 更新処理
	_, err = r.db.Exec(`
		UPDATE reports SET
			work_location = ?,
			today_goals = ?,
			today_work = ?,
			next_day_carry_over = ?,
			previous_day_issues = ?,
			status = ?,
			updated_at = ?
		WHERE id = ?
	`, report.WorkLocation, report.TodayGoals, report.TodayWork,
		report.NextDayCarryOver, report.PreviousDayIssues, report.Status,
		time.Now(), existingID)

	if err != nil {
		return fmt.Errorf("日報更新エラー: %w", err)
	}

	report.ID = existingID
	return nil
}

// Submit 日報を提出
func (r *ReportRepository) Submit(id int64) error {
	now := time.Now()
	_, err := r.db.Exec(`
		UPDATE reports SET
			status = ?,
			submitted_at = ?,
			updated_at = ?
		WHERE id = ?
	`, models.ReportStatusSubmitted, now, now, id)

	if err != nil {
		return fmt.Errorf("日報提出エラー: %w", err)
	}
	return nil
}

// GetByID IDで日報を取得
func (r *ReportRepository) GetByID(id int64) (*models.Report, error) {
	report := &models.Report{}
	var submittedAt sql.NullTime

	err := r.db.QueryRow(`
		SELECT id, date, work_location, name, today_goals, today_work,
			next_day_carry_over, previous_day_issues, status,
			created_at, updated_at, submitted_at
		FROM reports
		WHERE id = ?
	`, id).Scan(
		&report.ID, &report.Date, &report.WorkLocation, &report.Name,
		&report.TodayGoals, &report.TodayWork, &report.NextDayCarryOver,
		&report.PreviousDayIssues, &report.Status,
		&report.CreatedAt, &report.UpdatedAt, &submittedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("日報が見つかりません")
	}
	if err != nil {
		return nil, fmt.Errorf("日報取得エラー: %w", err)
	}

	if submittedAt.Valid {
		report.SubmittedAt = &submittedAt.Time
	}

	return report, nil
}

// GetAll すべての日報を取得（ステータスでフィルタ可能）
func (r *ReportRepository) GetAll(statusFilter *models.ReportStatus) ([]*models.Report, error) {
	var rows *sql.Rows
	var err error

	if statusFilter != nil {
		rows, err = r.db.Query(`
			SELECT id, date, work_location, name, today_goals, today_work,
				next_day_carry_over, previous_day_issues, status,
				created_at, updated_at, submitted_at
			FROM reports
			WHERE status = ?
			ORDER BY date DESC, created_at DESC
		`, *statusFilter)
	} else {
		rows, err = r.db.Query(`
			SELECT id, date, work_location, name, today_goals, today_work,
				next_day_carry_over, previous_day_issues, status,
				created_at, updated_at, submitted_at
			FROM reports
			ORDER BY date DESC, created_at DESC
		`)
	}

	if err != nil {
		return nil, fmt.Errorf("日報一覧取得エラー: %w", err)
	}
	defer rows.Close()

	var reports []*models.Report
	for rows.Next() {
		report := &models.Report{}
		var submittedAt sql.NullTime

		err := rows.Scan(
			&report.ID, &report.Date, &report.WorkLocation, &report.Name,
			&report.TodayGoals, &report.TodayWork, &report.NextDayCarryOver,
			&report.PreviousDayIssues, &report.Status,
			&report.CreatedAt, &report.UpdatedAt, &submittedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("日報スキャンエラー: %w", err)
		}

		if submittedAt.Valid {
			report.SubmittedAt = &submittedAt.Time
		}

		reports = append(reports, report)
	}

	return reports, nil
}

// GetPreviousDayIssues 前日の課題を取得（自動引継ぎ用）
func (r *ReportRepository) GetPreviousDayIssues(date string, name string) (string, error) {
	// 前日の日付を計算
	prevDate, err := getPreviousBusinessDay(date)
	if err != nil {
		return "", err
	}

	var nextDayCarryOver sql.NullString
	err = r.db.QueryRow(`
		SELECT next_day_carry_over
		FROM reports
		WHERE date = ? AND name = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, prevDate, name).Scan(&nextDayCarryOver)

	if err == sql.ErrNoRows {
		return "", nil // 前日の日報が存在しない場合は空文字を返す
	}
	if err != nil {
		return "", fmt.Errorf("前日の課題取得エラー: %w", err)
	}

	if nextDayCarryOver.Valid {
		return nextDayCarryOver.String, nil
	}
	return "", nil
}

// getPreviousBusinessDay 前営業日の日付を取得（簡易版：1日前を返す）
func getPreviousBusinessDay(date string) (string, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return "", fmt.Errorf("日付パースエラー: %w", err)
	}
	prevDay := t.AddDate(0, 0, -1)
	return prevDay.Format("2006-01-02"), nil
}
