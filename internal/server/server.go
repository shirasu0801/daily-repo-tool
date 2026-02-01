package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"daily-repo-tool/internal/database"
	"daily-repo-tool/internal/models"
)

// Server Webサーバー
type Server struct {
	db             *sql.DB
	reportRepo     *database.ReportRepository
}

// NewServer 新しいWebサーバーを作成
func NewServer(db *sql.DB) *Server {
	return &Server{
		db:         db,
		reportRepo: database.NewReportRepository(db),
	}
}

// Start サーバーを起動
func (s *Server) Start(port string) error {
	// 静的ファイルの配信
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// ルーティング
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/api/reports", s.handleReports)
	http.HandleFunc("/api/reports/", s.handleReportByID)
	http.HandleFunc("/api/reports/submit/", s.handleSubmit)
	http.HandleFunc("/api/reports/history", s.handleHistory)
	http.HandleFunc("/api/reports/previous-issues", s.handlePreviousIssues)

	addr := ":" + port
	fmt.Printf("日報作成Webツールが起動しました: http://localhost%s\n", addr)
	return http.ListenAndServe(addr, nil)
}

// handleIndex インデックスページ
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	html := getIndexHTML()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, html)
}

// handleReports 日報の作成・更新・一覧取得
func (s *Server) handleReports(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetReports(w, r)
	case http.MethodPost:
		s.handleCreateOrUpdateReport(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetReports 日報一覧を取得
func (s *Server) handleGetReports(w http.ResponseWriter, r *http.Request) {
	statusParam := r.URL.Query().Get("status")
	var statusFilter *models.ReportStatus

	if statusParam != "" {
		status := models.ReportStatus(statusParam)
		if status == models.ReportStatusDraft || status == models.ReportStatusSubmitted {
			statusFilter = &status
		}
	}

	reports, err := s.reportRepo.GetAll(statusFilter)
	if err != nil {
		http.Error(w, fmt.Sprintf("日報取得エラー: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(reports)
}

// handleCreateOrUpdateReport 日報を作成または更新（一時保存）
func (s *Server) handleCreateOrUpdateReport(w http.ResponseWriter, r *http.Request) {
	var report models.Report
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		http.Error(w, fmt.Sprintf("リクエスト解析エラー: %v", err), http.StatusBadRequest)
		return
	}

	// バリデーション
	if report.Date == "" {
		http.Error(w, "日付は必須です", http.StatusBadRequest)
		return
	}
	if report.Name == "" {
		http.Error(w, "氏名は必須です", http.StatusBadRequest)
		return
	}
	if report.WorkLocation == "" {
		http.Error(w, "作業場所は必須です", http.StatusBadRequest)
		return
	}

	// ステータスが指定されていない場合は一時保存
	if report.Status == "" {
		report.Status = models.ReportStatusDraft
	}

	// 作成または更新
	if err := s.reportRepo.CreateOrUpdate(&report); err != nil {
		http.Error(w, fmt.Sprintf("日報保存エラー: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(report)
}

// handleReportByID IDで日報を取得
func (s *Server) handleReportByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// URLからIDを抽出（例: /api/reports/1）
	idStr := r.URL.Path[len("/api/reports/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "無効なIDです", http.StatusBadRequest)
		return
	}

	report, err := s.reportRepo.GetByID(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("日報取得エラー: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(report)
}

// handleSubmit 日報を提出
func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// URLからIDを抽出
	idStr := r.URL.Path[len("/api/reports/submit/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "無効なIDです", http.StatusBadRequest)
		return
	}

	if err := s.reportRepo.Submit(id); err != nil {
		http.Error(w, fmt.Sprintf("日報提出エラー: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "日報を提出しました"})
}

// handleHistory 日報履歴を取得（一時保存と提出済みを分離）
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	draftStatus := models.ReportStatusDraft
	drafts, err := s.reportRepo.GetAll(&draftStatus)
	if err != nil {
		http.Error(w, fmt.Sprintf("一時保存日報取得エラー: %v", err), http.StatusInternalServerError)
		return
	}

	submittedStatus := models.ReportStatusSubmitted
	submitted, err := s.reportRepo.GetAll(&submittedStatus)
	if err != nil {
		http.Error(w, fmt.Sprintf("提出済み日報取得エラー: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"drafts":    drafts,
		"submitted": submitted,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(response)
}

// handlePreviousIssues 前日の課題を取得
func (s *Server) handlePreviousIssues(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	date := r.URL.Query().Get("date")
	name := r.URL.Query().Get("name")

	if date == "" || name == "" {
		http.Error(w, "dateとnameパラメータは必須です", http.StatusBadRequest)
		return
	}

	issues, err := s.reportRepo.GetPreviousDayIssues(date, name)
	if err != nil {
		http.Error(w, fmt.Sprintf("前日の課題取得エラー: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]string{
		"previous_day_issues": issues,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(response)
}
