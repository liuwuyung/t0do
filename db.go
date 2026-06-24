package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Task 任务数据结构
type Task struct {
	ID          string  `json:"id"`
	Text        string  `json:"text"`
	Completed   bool    `json:"completed"`
	Priority    int     `json:"priority"`
	CreatedAt   string  `json:"createdAt"`
	CompletedAt *string `json:"completedAt,omitempty"`
	DueDate     *string `json:"dueDate,omitempty"`
}

var db *sql.DB

// getDBPath 获取数据库文件路径，放在可执行文件同目录下
func getDBPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "t0do.dat"
	}
	return filepath.Join(filepath.Dir(exe), "t0do.dat")
}

// newUUID 使用 crypto/rand 生成 UUID v4
func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// initDB 初始化数据库，创建表
func initDB() error {
	path := getDBPath()
	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}

	// 启用 WAL 模式提升并发性能
	db.Exec("PRAGMA journal_mode=WAL")

	// 创建 tasks 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id TEXT PRIMARY KEY,
			text TEXT NOT NULL,
			completed INTEGER NOT NULL DEFAULT 0,
			priority INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			completed_at TEXT,
			due_date TEXT
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 tasks 表失败: %w", err)
	}

	// 创建 settings 表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("创建 settings 表失败: %w", err)
	}

	return nil
}

// getTasks 获取所有任务
func getTasks() ([]Task, error) {
	rows, err := db.Query(`
		SELECT id, text, completed, priority, created_at, completed_at, due_date
		FROM tasks ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("查询任务失败: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var completed int
		var completedAt, dueDate sql.NullString
		err := rows.Scan(&t.ID, &t.Text, &completed, &t.Priority,
			&t.CreatedAt, &completedAt, &dueDate)
		if err != nil {
			return nil, fmt.Errorf("扫描任务行失败: %w", err)
		}
		t.Completed = completed != 0
		if completedAt.Valid {
			t.CompletedAt = &completedAt.String
		}
		if dueDate.Valid {
			t.DueDate = &dueDate.String
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// addTask 添加新任务
func addTask(text string, priority int, dueDate string) (Task, error) {
	t := Task{
		ID:        newUUID(),
		Text:      text,
		Completed: false,
		Priority:  priority,
		CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}

	var dueDatePtr *string
	if dueDate != "" {
		dueDatePtr = &dueDate
		t.DueDate = dueDatePtr
	}

	_, err := db.Exec(
		"INSERT INTO tasks (id, text, completed, priority, created_at, due_date) VALUES (?, ?, 0, ?, ?, ?)",
		t.ID, t.Text, t.Priority, t.CreatedAt, dueDatePtr,
	)
	if err != nil {
		return Task{}, fmt.Errorf("添加任务失败: %w", err)
	}
	return t, nil
}

// updateTask 更新任务
func updateTask(id, text string, priority int, dueDate string) (Task, error) {
	var dueDatePtr *string
	if dueDate != "" {
		dueDatePtr = &dueDate
	}

	_, err := db.Exec(
		"UPDATE tasks SET text=?, priority=?, due_date=? WHERE id=?",
		text, priority, dueDatePtr, id,
	)
	if err != nil {
		return Task{}, fmt.Errorf("更新任务失败: %w", err)
	}

	return getTask(id)
}

// completeTask 标记任务为已完成
func completeTask(id string) (Task, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := db.Exec(
		"UPDATE tasks SET completed=1, completed_at=? WHERE id=?",
		now, id,
	)
	if err != nil {
		return Task{}, fmt.Errorf("完成任务失败: %w", err)
	}
	return getTask(id)
}

// uncompleteTask 取消任务完成状态
func uncompleteTask(id string) (Task, error) {
	_, err := db.Exec(
		"UPDATE tasks SET completed=0, completed_at=NULL WHERE id=?",
		id,
	)
	if err != nil {
		return Task{}, fmt.Errorf("取消完成任务失败: %w", err)
	}
	return getTask(id)
}

// deleteTask 删除任务
func deleteTask(id string) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("删除任务失败: %w", err)
	}
	return nil
}

// getTask 获取单个任务
func getTask(id string) (Task, error) {
	var t Task
	var completed int
	var completedAt, dueDate sql.NullString

	err := db.QueryRow(
		"SELECT id, text, completed, priority, created_at, completed_at, due_date FROM tasks WHERE id=?",
		id,
	).Scan(&t.ID, &t.Text, &completed, &t.Priority,
		&t.CreatedAt, &completedAt, &dueDate)
	if err != nil {
		return Task{}, fmt.Errorf("查询任务失败: %w", err)
	}

	t.Completed = completed != 0
	if completedAt.Valid {
		t.CompletedAt = &completedAt.String
	}
	if dueDate.Valid {
		t.DueDate = &dueDate.String
	}
	return t, nil
}

// getSetting 获取设置项
func getSetting(key string) (string, error) {
	var value string
	err := db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("查询设置失败: %w", err)
	}
	return value, nil
}

// setSetting 保存设置项
func setSetting(key, value string) error {
	_, err := db.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=?",
		key, value, value,
	)
	if err != nil {
		return fmt.Errorf("保存设置失败: %w", err)
	}
	return nil
}

// getAllSettings 获取所有设置
func getAllSettings() (map[string]string, error) {
	rows, err := db.Query("SELECT key, value FROM settings")
	if err != nil {
		return nil, fmt.Errorf("查询所有设置失败: %w", err)
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("扫描设置行失败: %w", err)
		}
		settings[key] = value
	}
	return settings, rows.Err()
}

// importTasks 批量导入任务（用于 localStorage 数据迁移）
func importTasks(tasks []Task) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO tasks (id, text, completed, priority, created_at, completed_at, due_date)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("预编译语句失败: %w", err)
	}
	defer stmt.Close()

	for _, t := range tasks {
		completed := 0
		if t.Completed {
			completed = 1
		}
		_, err := stmt.Exec(t.ID, t.Text, completed, t.Priority,
			t.CreatedAt, t.CompletedAt, t.DueDate)
		if err != nil {
			return fmt.Errorf("导入任务失败: %w", err)
		}
	}

	return tx.Commit()
}

// saveAllSettings 批量保存设置
func saveAllSettings(settings map[string]string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=?",
	)
	if err != nil {
		return fmt.Errorf("预编译语句失败: %w", err)
	}
	defer stmt.Close()

	for k, v := range settings {
		if _, err := stmt.Exec(k, v, v); err != nil {
			return fmt.Errorf("导入设置失败: %w", err)
		}
	}

	return tx.Commit()
}

// AllData 一次性返回所有数据，减少前端 IPC 调用次数
type AllData struct {
	Tasks    []Task            `json:"tasks"`
	Settings map[string]string `json:"settings"`
}

// getAllData 获取全部数据（任务 + 设置）
func getAllData() AllData {
	tasks, err := getTasks()
	if err != nil {
		println("获取任务失败:", err.Error())
		tasks = []Task{}
	}
	settings, err := getAllSettings()
	if err != nil {
		println("获取设置失败:", err.Error())
		settings = make(map[string]string)
	}
	if settings == nil {
		settings = make(map[string]string)
	}
	return AllData{Tasks: tasks, Settings: settings}
}

// closeDB 关闭数据库连接
func closeDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
