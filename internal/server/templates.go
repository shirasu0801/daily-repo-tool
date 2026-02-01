package server

// getIndexHTML メインのHTMLページ
func getIndexHTML() string {
	return `<!DOCTYPE html>
<html lang="ja">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>日報作成ツール</title>
	<link rel="stylesheet" href="/static/style.css">
</head>
<body>
	<div class="container">
		<header>
			<h1>日報作成ツール</h1>
		</header>

		<main>
			<!-- タブ切り替え -->
			<div class="tabs">
				<button class="tab-button active" onclick="switchTab('form')">日報作成</button>
				<button class="tab-button" onclick="switchTab('history')">履歴</button>
			</div>

			<!-- 日報作成フォーム -->
			<div id="form-tab" class="tab-content active">
				<form id="report-form" class="report-form">
					<div class="form-group">
						<label for="date">日付 <span class="required">*</span></label>
						<input type="date" id="date" name="date" required>
					</div>

					<div class="form-group">
						<label for="work-location">作業場所 <span class="required">*</span></label>
						<select id="work-location" name="work_location" required>
							<option value="">選択してください</option>
							<option value="office">オフィス</option>
							<option value="remote">在宅</option>
							<option value="outgoing">外出</option>
						</select>
					</div>

					<div class="form-group">
						<label for="name">氏名 <span class="required">*</span></label>
						<input type="text" id="name" name="name" required>
					</div>

					<div class="form-group">
						<label for="previous-day-issues">前日の課題（自動引継ぎ）</label>
						<textarea id="previous-day-issues" name="previous_day_issues" rows="3" readonly></textarea>
						<button type="button" class="btn-secondary" onclick="loadPreviousIssues()">前日の課題を読み込む</button>
					</div>

					<div class="form-group">
						<label for="today-goals">今日の目標（ToDoタスク）</label>
						<textarea id="today-goals" name="today_goals" rows="5"></textarea>
					</div>

					<div class="form-group">
						<label for="today-work">今日実施した業務内容</label>
						<textarea id="today-work" name="today_work" rows="8"></textarea>
					</div>

					<div class="form-group">
						<label for="next-day-carry-over">翌営業日の持ち越し事項</label>
						<textarea id="next-day-carry-over" name="next_day_carry_over" rows="5"></textarea>
					</div>

					<div class="form-actions">
						<button type="button" class="btn-secondary" onclick="saveDraft()">一時保存</button>
						<button type="button" class="btn-primary" onclick="submitReport()">提出</button>
					</div>
				</form>
			</div>

			<!-- 履歴タブ -->
			<div id="history-tab" class="tab-content">
				<div class="history-section">
					<h2>一時保存</h2>
					<div id="drafts-list" class="reports-list"></div>
				</div>

				<div class="history-section">
					<h2>提出済み</h2>
					<div id="submitted-list" class="reports-list"></div>
				</div>
			</div>
		</main>

		<div id="message" class="message"></div>
	</div>

	<script src="/static/app.js"></script>
</body>
</html>`
}
