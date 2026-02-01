// グローバル変数
let currentReportId = null;

// ページ読み込み時の初期化
document.addEventListener('DOMContentLoaded', function() {
	// 今日の日付を設定
	const today = new Date().toISOString().split('T')[0];
	document.getElementById('date').value = today;

	// 日付変更時に前日の課題を自動読み込み
	document.getElementById('date').addEventListener('change', function() {
		loadPreviousIssues();
	});

	// 履歴タブを開いたときに履歴を読み込む
	const historyTab = document.querySelector('.tab-button:last-child');
	if (historyTab) {
		historyTab.addEventListener('click', function() {
			setTimeout(loadHistory, 100);
		});
	}
});

// タブ切り替え
function switchTab(tabName) {
	// すべてのタブコンテンツを非表示
	document.querySelectorAll('.tab-content').forEach(tab => {
		tab.classList.remove('active');
	});

	// すべてのタブボタンのactiveクラスを削除
	document.querySelectorAll('.tab-button').forEach(btn => {
		btn.classList.remove('active');
	});

	// 選択されたタブを表示
	if (tabName === 'form') {
		document.getElementById('form-tab').classList.add('active');
		document.querySelectorAll('.tab-button')[0].classList.add('active');
	} else if (tabName === 'history') {
		document.getElementById('history-tab').classList.add('active');
		document.querySelectorAll('.tab-button')[1].classList.add('active');
		loadHistory();
	}
}

// 前日の課題を読み込む
async function loadPreviousIssues() {
	const date = document.getElementById('date').value;
	const name = document.getElementById('name').value;

	if (!date || !name) {
		return;
	}

	try {
		const response = await fetch(`/api/reports/previous-issues?date=${date}&name=${encodeURIComponent(name)}`);
		if (response.ok) {
			const data = await response.json();
			document.getElementById('previous-day-issues').value = data.previous_day_issues || '';
		}
	} catch (error) {
		console.error('前日の課題読み込みエラー:', error);
	}
}

// 一時保存
async function saveDraft() {
	const formData = getFormData();
	if (!validateForm(formData)) {
		return;
	}

	formData.status = 'draft';

	try {
		const response = await fetch('/api/reports', {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
			},
			body: JSON.stringify(formData)
		});

		if (response.ok) {
			const report = await response.json();
			currentReportId = report.id;
			showMessage('一時保存しました', 'success');
		} else {
			const error = await response.text();
			showMessage('一時保存に失敗しました: ' + error, 'error');
		}
	} catch (error) {
		showMessage('一時保存に失敗しました: ' + error.message, 'error');
	}
}

// 提出
async function submitReport() {
	const formData = getFormData();
	if (!validateForm(formData)) {
		return;
	}

	// 確認ダイアログ
	if (!confirm('日報を提出しますか？提出後は編集できません。')) {
		return;
	}

	formData.status = 'draft'; // まず一時保存として保存

	try {
		// まず保存
		const saveResponse = await fetch('/api/reports', {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
			},
			body: JSON.stringify(formData)
		});

		if (!saveResponse.ok) {
			const error = await saveResponse.text();
			showMessage('日報の保存に失敗しました: ' + error, 'error');
			return;
		}

		const report = await saveResponse.json();
		currentReportId = report.id;

		// 提出処理
		const submitResponse = await fetch(`/api/reports/submit/${report.id}`, {
			method: 'POST'
		});

		if (submitResponse.ok) {
			showMessage('日報を提出しました', 'success');
			// フォームをリセット
			resetForm();
			// 履歴タブに切り替え
			setTimeout(() => switchTab('history'), 1000);
		} else {
			const error = await submitResponse.text();
			showMessage('提出に失敗しました: ' + error, 'error');
		}
	} catch (error) {
		showMessage('提出に失敗しました: ' + error.message, 'error');
	}
}

// フォームデータを取得
function getFormData() {
	return {
		date: document.getElementById('date').value,
		work_location: document.getElementById('work-location').value,
		name: document.getElementById('name').value,
		previous_day_issues: document.getElementById('previous-day-issues').value,
		today_goals: document.getElementById('today-goals').value,
		today_work: document.getElementById('today-work').value,
		next_day_carry_over: document.getElementById('next-day-carry-over').value
	};
}

// フォームバリデーション
function validateForm(data) {
	if (!data.date) {
		showMessage('日付を入力してください', 'error');
		return false;
	}
	if (!data.work_location) {
		showMessage('作業場所を選択してください', 'error');
		return false;
	}
	if (!data.name) {
		showMessage('氏名を入力してください', 'error');
		return false;
	}
	return true;
}

// フォームをリセット
function resetForm() {
	document.getElementById('report-form').reset();
	const today = new Date().toISOString().split('T')[0];
	document.getElementById('date').value = today;
	currentReportId = null;
}

// 履歴を読み込む
async function loadHistory() {
	try {
		const response = await fetch('/api/reports/history');
		if (!response.ok) {
			throw new Error('履歴の取得に失敗しました');
		}

		const data = await response.json();
		displayReports(data.drafts, 'drafts-list', 'draft');
		displayReports(data.submitted, 'submitted-list', 'submitted');
	} catch (error) {
		showMessage('履歴の読み込みに失敗しました: ' + error.message, 'error');
	}
}

// 日報一覧を表示
function displayReports(reports, containerId, status) {
	const container = document.getElementById(containerId);
	
	if (!reports || reports.length === 0) {
		container.innerHTML = '<div class="empty-message">日報がありません</div>';
		return;
	}

	container.innerHTML = reports.map(report => {
		const workLocationMap = {
			'office': 'オフィス',
			'remote': '在宅',
			'outgoing': '外出'
		};

		const submittedDate = report.submitted_at 
			? new Date(report.submitted_at).toLocaleString('ja-JP')
			: '';

		return `
			<div class="report-item">
				<div class="report-item-header">
					<span class="report-item-date">${report.date}</span>
					<span class="report-item-status ${status}">${status === 'draft' ? '一時保存' : '提出済み'}</span>
				</div>
				<div class="report-item-info">
					<div><strong>氏名:</strong> ${escapeHtml(report.name)}</div>
					<div><strong>作業場所:</strong> ${workLocationMap[report.work_location] || report.work_location}</div>
					${submittedDate ? `<div><strong>提出日時:</strong> ${submittedDate}</div>` : ''}
				</div>
				${report.previous_day_issues ? `
					<div class="report-item-content">
						<h4>前日の課題</h4>
						<p>${escapeHtml(report.previous_day_issues)}</p>
					</div>
				` : ''}
				${report.today_goals ? `
					<div class="report-item-content">
						<h4>今日の目標</h4>
						<p>${escapeHtml(report.today_goals)}</p>
					</div>
				` : ''}
				${report.today_work ? `
					<div class="report-item-content">
						<h4>今日実施した業務内容</h4>
						<p>${escapeHtml(report.today_work)}</p>
					</div>
				` : ''}
				${report.next_day_carry_over ? `
					<div class="report-item-content">
						<h4>翌営業日の持ち越し事項</h4>
						<p>${escapeHtml(report.next_day_carry_over)}</p>
					</div>
				` : ''}
				${status === 'draft' ? `
					<div class="report-item-actions">
						<button class="btn-secondary btn-small" onclick="loadReport(${report.id})">編集</button>
					</div>
				` : ''}
			</div>
		`;
	}).join('');
}

// 日報を読み込んでフォームに設定
async function loadReport(id) {
	try {
		const response = await fetch(`/api/reports/${id}`);
		if (!response.ok) {
			throw new Error('日報の取得に失敗しました');
		}

		const report = await response.json();
		currentReportId = id;

		// フォームに値を設定
		document.getElementById('date').value = report.date;
		document.getElementById('work-location').value = report.work_location;
		document.getElementById('name').value = report.name;
		document.getElementById('previous-day-issues').value = report.previous_day_issues || '';
		document.getElementById('today-goals').value = report.today_goals || '';
		document.getElementById('today-work').value = report.today_work || '';
		document.getElementById('next-day-carry-over').value = report.next_day_carry_over || '';

		// フォームタブに切り替え
		switchTab('form');

		// ページトップにスクロール
		window.scrollTo(0, 0);
	} catch (error) {
		showMessage('日報の読み込みに失敗しました: ' + error.message, 'error');
	}
}

// HTMLエスケープ
function escapeHtml(text) {
	if (!text) return '';
	const div = document.createElement('div');
	div.textContent = text;
	return div.innerHTML;
}

// メッセージを表示
function showMessage(message, type) {
	const messageEl = document.getElementById('message');
	messageEl.textContent = message;
	messageEl.className = `message ${type}`;
	
	setTimeout(() => {
		messageEl.className = 'message';
	}, 3000);
}
