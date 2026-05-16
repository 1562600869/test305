package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Employee struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Department   string `json:"department"`
	Level        int    `json:"level"`
	SupervisorID int    `json:"supervisor_id"`
	IsHR         bool   `json:"is_hr"`
}

type VacationType struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type VacationQuota struct {
	ID           int `json:"id"`
	EmployeeID   int `json:"employee_id"`
	VacationType int `json:"vacation_type"`
	Year         int `json:"year"`
	TotalDays    int `json:"total_days"`
	UsedDays     int `json:"used_days"`
}

type VacationRequest struct {
	ID           int       `json:"id"`
	EmployeeID   int       `json:"employee_id"`
	VacationType int       `json:"vacation_type"`
	StartDate    string    `json:"start_date"`
	EndDate      string    `json:"end_date"`
	Days         float64   `json:"days"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"`
	CurrentLevel int       `json:"current_level"`
	CreatedAt    time.Time `json:"created_at"`
}

type ApprovalRecord struct {
	ID        int       `json:"id"`
	RequestID int       `json:"request_id"`
	ApproverID int      `json:"approver_id"`
	Level     int       `json:"level"`
	Action    string    `json:"action"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

type Holiday struct {
	ID   int    `json:"id"`
	Date string `json:"date"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type Attendance struct {
	ID          int       `json:"id"`
	EmployeeID  int       `json:"employee_id"`
	Date        string    `json:"date"`
	CheckIn     string    `json:"check_in"`
	CheckOut    string    `json:"check_out"`
	IsLate      bool      `json:"is_late"`
	IsEarlyLeave bool    `json:"is_early_leave"`
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./vacation.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables := `
	CREATE TABLE IF NOT EXISTS employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		department TEXT NOT NULL,
		level INTEGER NOT NULL,
		supervisor_id INTEGER,
		is_hr BOOLEAN DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS vacation_types (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS vacation_quotas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		employee_id INTEGER NOT NULL,
		vacation_type INTEGER NOT NULL,
		year INTEGER NOT NULL,
		total_days INTEGER NOT NULL,
		used_days INTEGER DEFAULT 0,
		UNIQUE(employee_id, vacation_type, year)
	);

	CREATE TABLE IF NOT EXISTS vacation_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		employee_id INTEGER NOT NULL,
		vacation_type INTEGER NOT NULL,
		start_date TEXT NOT NULL,
		end_date TEXT NOT NULL,
		days REAL NOT NULL,
		reason TEXT,
		status TEXT DEFAULT 'pending_manager',
		current_level INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS approval_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		request_id INTEGER NOT NULL,
		approver_id INTEGER NOT NULL,
		level INTEGER NOT NULL,
		action TEXT NOT NULL,
		comment TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS holidays (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		type TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS makeup_workdays (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS attendance (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		employee_id INTEGER NOT NULL,
		date TEXT NOT NULL,
		check_in TEXT,
		check_out TEXT,
		is_late BOOLEAN DEFAULT 0,
		is_early_leave BOOLEAN DEFAULT 0,
		UNIQUE(employee_id, date)
	);
	`
	_, err = db.Exec(createTables)
	if err != nil {
		log.Fatal(err)
	}

	initData()
}

func initData() {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM vacation_types").Scan(&count)
	if count == 0 {
		types := []VacationType{
			{1, "年假"}, {2, "病假"}, {3, "事假"}, {4, "调休"}, {5, "产假"}, {6, "陪产假"},
		}
		for _, t := range types {
			db.Exec("INSERT INTO vacation_types (id, name) VALUES (?, ?)", t.ID, t.Name)
		}
	}

	db.QueryRow("SELECT COUNT(*) FROM employees").Scan(&count)
	if count == 0 {
		employees := []Employee{
			{1, "张三", "技术部", 3, 2, false},
			{2, "李四", "技术部", 4, 3, false},
			{3, "王五", "技术部", 5, 0, false},
			{4, "赵六", "人力资源部", 3, 0, true},
		}
		for _, e := range employees {
			db.Exec("INSERT INTO employees (id, name, department, level, supervisor_id, is_hr) VALUES (?, ?, ?, ?, ?, ?)",
				e.ID, e.Name, e.Department, e.Level, e.SupervisorID, e.IsHR)
		}
		quotas := []struct {
			empID    int
			vacType  int
			total    int
		}{
			{1, 1, 15}, {1, 2, 10}, {1, 3, 10}, {1, 4, 5}, {1, 5, 98}, {1, 6, 15},
			{2, 1, 18}, {2, 2, 12}, {2, 3, 12}, {2, 4, 5}, {2, 5, 98}, {2, 6, 15},
			{3, 1, 20}, {3, 2, 15}, {3, 3, 15}, {3, 4, 5}, {3, 5, 98}, {3, 6, 15},
			{4, 1, 15}, {4, 2, 10}, {4, 3, 10}, {4, 4, 5}, {4, 5, 98}, {4, 6, 15},
		}
		year := time.Now().Year()
		for _, q := range quotas {
			db.Exec("INSERT INTO vacation_quotas (employee_id, vacation_type, year, total_days) VALUES (?, ?, ?, ?)",
				q.empID, q.vacType, year, q.total)
		}
	}

	db.QueryRow("SELECT COUNT(*) FROM holidays").Scan(&count)
	if count == 0 {
		holidays := []Holiday{
			{0, "2026-01-01", "元旦", "holiday"},
			{0, "2026-01-25", "春节", "holiday"},
			{0, "2026-01-26", "春节", "holiday"},
			{0, "2026-01-27", "春节", "holiday"},
		}
		for _, h := range holidays {
			db.Exec("INSERT INTO holidays (date, name, type) VALUES (?, ?, ?)", h.Date, h.Name, h.Type)
		}
	}

	db.QueryRow("SELECT COUNT(*) FROM makeup_workdays").Scan(&count)
	if count == 0 {
		makeupDays := []struct {
			date string
			name string
		}{
			{"2026-01-24", "春节补班"},
			{"2026-02-01", "春节补班"},
		}
		for _, d := range makeupDays {
			db.Exec("INSERT INTO makeup_workdays (date, name) VALUES (?, ?)", d.date, d.name)
		}
	}
}

func isWorkDay(dateStr string) bool {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false
	}
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM makeup_workdays WHERE date = ?", dateStr).Scan(&count)
	if err == nil && count > 0 {
		return true
	}
	var hType string
	err = db.QueryRow("SELECT type FROM holidays WHERE date = ?", dateStr).Scan(&hType)
	if err == nil {
		return hType == "workday"
	}
	return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday
}

func calculateWorkDays(startDate, endDate string) int {
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)
	days := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if isWorkDay(d.Format("2006-01-02")) {
			days++
		}
	}
	return days
}

func getEmployees(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, err := db.Query("SELECT id, name, department, level, supervisor_id, is_hr FROM employees")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var employees []Employee
	for rows.Next() {
		var e Employee
		rows.Scan(&e.ID, &e.Name, &e.Department, &e.Level, &e.SupervisorID, &e.IsHR)
		employees = append(employees, e)
	}
	json.NewEncoder(w).Encode(employees)
}

func getVacationTypes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, _ := db.Query("SELECT id, name FROM vacation_types")
	var types []VacationType
	for rows.Next() {
		var t VacationType
		rows.Scan(&t.ID, &t.Name)
		types = append(types, t)
	}
	json.NewEncoder(w).Encode(types)
}

func getVacationQuotas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	empID := r.URL.Query().Get("employee_id")
	year := time.Now().Year()
	query := `
		SELECT q.id, q.employee_id, q.vacation_type, q.year, q.total_days, q.used_days
		FROM vacation_quotas q WHERE q.year = ?`
	var rows *sql.Rows
	var err error
	if empID != "" {
		rows, err = db.Query(query+" AND q.employee_id = ?", year, empID)
	} else {
		rows, err = db.Query(query, year)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var quotas []VacationQuota
	for rows.Next() {
		var q VacationQuota
		rows.Scan(&q.ID, &q.EmployeeID, &q.VacationType, &q.Year, &q.TotalDays, &q.UsedDays)
		quotas = append(quotas, q)
	}
	json.NewEncoder(w).Encode(quotas)
}

func createVacationRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req VacationRequest
	json.NewDecoder(r.Body).Decode(&req)
	days := calculateWorkDays(req.StartDate, req.EndDate)
	req.Days = float64(days)
	result, _ := db.Exec(`INSERT INTO vacation_requests 
		(employee_id, vacation_type, start_date, end_date, days, reason, status, current_level)
		VALUES (?, ?, ?, ?, ?, ?, 'pending_manager', 1)`,
		req.EmployeeID, req.VacationType, req.StartDate, req.EndDate, req.Days, req.Reason)
	id64, _ := result.LastInsertId()
	req.ID = int(id64)
	req.Status = "pending_manager"
	req.CurrentLevel = 1
	json.NewEncoder(w).Encode(req)
}

func getVacationRequests(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	empID := r.URL.Query().Get("employee_id")
	approverID := r.URL.Query().Get("approver_id")
	var rows *sql.Rows
	if approverID != "" {
		rows, _ = db.Query(`
			SELECT r.id, r.employee_id, r.vacation_type, r.start_date, r.end_date, r.days, r.reason, r.status, r.current_level, r.created_at
			FROM vacation_requests r
			WHERE r.status = 'pending' AND r.current_level IN (1, 2)
			ORDER BY r.created_at DESC`)
	} else if empID != "" {
		rows, _ = db.Query(`
			SELECT r.id, r.employee_id, r.vacation_type, r.start_date, r.end_date, r.days, r.reason, r.status, r.current_level, r.created_at
			FROM vacation_requests r WHERE r.employee_id = ?
			ORDER BY r.created_at DESC`, empID)
	} else {
		rows, _ = db.Query(`
			SELECT r.id, r.employee_id, r.vacation_type, r.start_date, r.end_date, r.days, r.reason, r.status, r.current_level, r.created_at
			FROM vacation_requests r ORDER BY r.created_at DESC`)
	}
	var requests []VacationRequest
	for rows.Next() {
		var req VacationRequest
		rows.Scan(&req.ID, &req.EmployeeID, &req.VacationType, &req.StartDate, &req.EndDate, &req.Days, &req.Reason, &req.Status, &req.CurrentLevel, &req.CreatedAt)
		requests = append(requests, req)
	}
	json.NewEncoder(w).Encode(requests)
}

func approveRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.URL.Path[len("/api/requests/"):]
	idStr = strings.TrimSuffix(idStr, "/approve")
	id, _ := strconv.Atoi(idStr)
	var data struct {
		ApproverID int    `json:"approver_id"`
		Level      int    `json:"level"`
		Action     string `json:"action"`
		Comment    string `json:"comment"`
	}
	json.NewDecoder(r.Body).Decode(&data)
	tx, _ := db.Begin()
	var req VacationRequest
	tx.QueryRow("SELECT employee_id, vacation_type, days, status, current_level FROM vacation_requests WHERE id = ?", id).Scan(
		&req.EmployeeID, &req.VacationType, &req.Days, &req.Status, &req.CurrentLevel)
	
	if data.Level == 1 {
		if req.Status != "pending_manager" {
			tx.Rollback()
			http.Error(w, "状态不匹配，无法操作", http.StatusBadRequest)
			return
		}
	} else if data.Level == 2 {
		if req.Status != "pending_hr" {
			tx.Rollback()
			http.Error(w, "状态不匹配，无法操作", http.StatusBadRequest)
			return
		}
	}
	
	if data.Action == "reject" {
		tx.Exec("UPDATE vacation_requests SET status = 'rejected' WHERE id = ?", id)
	} else if data.Action == "approve" {
		if data.Level == 1 {
			tx.Exec("UPDATE vacation_requests SET status = 'pending_hr', current_level = 2 WHERE id = ?", id)
		} else if data.Level == 2 {
			var remaining int
			err := tx.QueryRow("SELECT total_days - used_days FROM vacation_quotas WHERE employee_id = ? AND vacation_type = ? AND year = ?",
				req.EmployeeID, req.VacationType, time.Now().Year()).Scan(&remaining)
			if err != nil || int(req.Days) > remaining {
				tx.Rollback()
				http.Error(w, "假期余额不足", http.StatusBadRequest)
				return
			}
			tx.Exec("UPDATE vacation_requests SET status = 'approved' WHERE id = ?", id)
			tx.Exec("UPDATE vacation_quotas SET used_days = used_days + ? WHERE employee_id = ? AND vacation_type = ? AND year = ?",
				int(req.Days), req.EmployeeID, req.VacationType, time.Now().Year())
		}
	}
	tx.Exec(`INSERT INTO approval_records (request_id, approver_id, level, action, comment)
		VALUES (?, ?, ?, ?, ?)`, id, data.ApproverID, data.Level, data.Action, data.Comment)
	tx.Commit()
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func getHolidays(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, _ := db.Query("SELECT id, date, name, type FROM holidays ORDER BY date")
	var holidays []Holiday
	for rows.Next() {
		var h Holiday
		rows.Scan(&h.ID, &h.Date, &h.Name, &h.Type)
		holidays = append(holidays, h)
	}
	json.NewEncoder(w).Encode(holidays)
}

func checkIn(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var data struct {
		EmployeeID int    `json:"employee_id"`
		Date       string `json:"date"`
		Time       string `json:"time"`
	}
	json.NewDecoder(r.Body).Decode(&data)
	standardTime, _ := time.Parse("15:04", "09:00")
	checkTime, _ := time.Parse("15:04", data.Time)
	isLate := checkTime.After(standardTime)
	_, err := db.Exec(`INSERT INTO attendance (employee_id, date, check_in, is_late)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(employee_id, date) DO UPDATE SET check_in = ?, is_late = ?`,
		data.EmployeeID, data.Date, data.Time, isLate, data.Time, isLate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "is_late": isLate})
}

func checkOut(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var data struct {
		EmployeeID int    `json:"employee_id"`
		Date       string `json:"date"`
		Time       string `json:"time"`
	}
	json.NewDecoder(r.Body).Decode(&data)
	standardTime, _ := time.Parse("15:04", "18:00")
	checkTime, _ := time.Parse("15:04", data.Time)
	isEarly := checkTime.Before(standardTime)
	_, err := db.Exec(`INSERT INTO attendance (employee_id, date, check_out, is_early_leave)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(employee_id, date) DO UPDATE SET check_out = ?, is_early_leave = ?`,
		data.EmployeeID, data.Date, data.Time, isEarly, data.Time, isEarly)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"status": "success", "is_early_leave": isEarly})
}

func getAttendance(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	empID := r.URL.Query().Get("employee_id")
	month := r.URL.Query().Get("month")
	query := `SELECT id, employee_id, date, check_in, check_out, is_late, is_early_leave FROM attendance WHERE 1=1`
	args := []interface{}{}
	if empID != "" {
		query += " AND employee_id = ?"
		args = append(args, empID)
	}
	if month != "" {
		query += " AND date LIKE ?"
		args = append(args, month+"%")
	}
	query += " ORDER BY date DESC"
	rows, _ := db.Query(query, args...)
	var records []Attendance
	for rows.Next() {
		var a Attendance
		rows.Scan(&a.ID, &a.EmployeeID, &a.Date, &a.CheckIn, &a.CheckOut, &a.IsLate, &a.IsEarlyLeave)
		records = append(records, a)
	}
	json.NewEncoder(w).Encode(records)
}

func getApprovalRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	reqID := r.URL.Query().Get("request_id")
	rows, _ := db.Query(`
		SELECT a.id, a.request_id, a.approver_id, a.level, a.action, a.comment, a.created_at, e.name
		FROM approval_records a JOIN employees e ON a.approver_id = e.id
		WHERE a.request_id = ? ORDER BY a.created_at`, reqID)
	var records []map[string]interface{}
	for rows.Next() {
		var id, reqID, approverID, level int
		var action, comment, name string
		var createdAt time.Time
		rows.Scan(&id, &reqID, &approverID, &level, &action, &comment, &createdAt, &name)
		records = append(records, map[string]interface{}{
			"id": id, "request_id": reqID, "approver_id": approverID,
			"approver_name": name, "level": level, "action": action,
			"comment": comment, "created_at": createdAt,
		})
	}
	json.NewEncoder(w).Encode(records)
}

func main() {
	initDB()
	defer db.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/employees", getEmployees)
	http.HandleFunc("/api/vacation-types", getVacationTypes)
	http.HandleFunc("/api/quotas", getVacationQuotas)
	http.HandleFunc("/api/requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createVacationRequest(w, r)
		} else {
			getVacationRequests(w, r)
		}
	})
	http.HandleFunc("/api/requests/", approveRequest)
	http.HandleFunc("/api/holidays", getHolidays)
	http.HandleFunc("/api/checkin", checkIn)
	http.HandleFunc("/api/checkout", checkOut)
	http.HandleFunc("/api/attendance", getAttendance)
	http.HandleFunc("/api/approvals", getApprovalRecords)

	fmt.Println("Server starting on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
