package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Technician struct {
	ID         int64    `json:"id"`
	Nickname   string   `json:"nickname"`
	Phone      string   `json:"phone"`
	Skills     []string `json:"skills"`
	Level      string   `json:"level"`
	Status     string   `json:"status"`
	CreatedAt  string   `json:"created_at"`
}

type Service struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Duration  int    `json:"duration"`
	Price     int    `json:"price"`
	CreatedAt string `json:"created_at"`
}

type Booking struct {
	ID           int64  `json:"id"`
	CustomerName string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	ServiceID    int64  `json:"service_id"`
	ServiceName  string `json:"service_name,omitempty"`
	ServiceType  string `json:"service_type,omitempty"`
	TechnicianID int64  `json:"technician_id"`
	TechnicianName string `json:"technician_name,omitempty"`
	DateTime     string `json:"date_time"`
	EndTime      string `json:"end_time,omitempty"`
	Status       string `json:"status"`
	Duration     int    `json:"duration,omitempty"`
	Price        int    `json:"price,omitempty"`
	CreatedAt    string `json:"created_at"`
}

type MonthlyStats struct {
	Type          string `json:"type"`
	Count         int    `json:"count"`
	TotalIncome   int    `json:"total_income"`
}

var db *sql.DB

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./massage.db?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	_, err = db.Exec("PRAGMA journal_mode=WAL")
	if err != nil {
		return err
	}

	_, err = db.Exec("PRAGMA busy_timeout=5000")
	if err != nil {
		return err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS technicians (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		phone TEXT NOT NULL,
		skills TEXT NOT NULL,
		level TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT '在岗',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		duration INTEGER NOT NULL,
		price INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS bookings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_name TEXT NOT NULL,
		customer_phone TEXT NOT NULL,
		service_id INTEGER NOT NULL,
		technician_id INTEGER NOT NULL,
		date_time DATETIME NOT NULL,
		end_time DATETIME NOT NULL,
		status TEXT NOT NULL DEFAULT '待服务',
		duration INTEGER NOT NULL,
		price INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (service_id) REFERENCES services(id),
		FOREIGN KEY (technician_id) REFERENCES technicians(id)
	);

	CREATE INDEX IF NOT EXISTS idx_bookings_technician_time ON bookings(technician_id, date_time, end_time);
	CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings(status);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return err
	}

	return nil
}

func (t *Technician) Create() error {
	if err := validateLevel(t.Level); err != nil {
		return err
	}
	skillsStr := stringsJoin(t.Skills, ",")
	result, err := db.Exec(`
		INSERT INTO technicians (nickname, phone, skills, level, status)
		VALUES (?, ?, ?, ?, ?)
	`, t.Nickname, t.Phone, skillsStr, t.Level, t.Status)
	if err != nil {
		return err
	}
	t.ID, err = result.LastInsertId()
	return err
}

func GetTechnicians() ([]Technician, error) {
	rows, err := db.Query(`
		SELECT id, nickname, phone, skills, level, status, created_at
		FROM technicians ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var technicians []Technician
	for rows.Next() {
		var t Technician
		var skillsStr string
		err := rows.Scan(&t.ID, &t.Nickname, &t.Phone, &skillsStr, &t.Level, &t.Status, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		t.Skills = stringsSplit(skillsStr, ",")
		technicians = append(technicians, t)
	}
	return technicians, nil
}

func GetTechnicianByID(id int64) (*Technician, error) {
	var t Technician
	var skillsStr string
	err := db.QueryRow(`
		SELECT id, nickname, phone, skills, level, status, created_at
		FROM technicians WHERE id = ?
	`, id).Scan(&t.ID, &t.Nickname, &t.Phone, &skillsStr, &t.Level, &t.Status, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.Skills = stringsSplit(skillsStr, ",")
	return &t, nil
}

func (t *Technician) Update() error {
	if err := validateLevel(t.Level); err != nil {
		return err
	}
	skillsStr := stringsJoin(t.Skills, ",")
	_, err := db.Exec(`
		UPDATE technicians SET nickname=?, phone=?, skills=?, level=?, status=?
		WHERE id=?
	`, t.Nickname, t.Phone, skillsStr, t.Level, t.Status, t.ID)
	return err
}

func DeleteTechnician(id int64) error {
	_, err := db.Exec("DELETE FROM technicians WHERE id=?", id)
	return err
}

func (s *Service) Create() error {
	if err := validateServiceType(s.Type); err != nil {
		return err
	}
	result, err := db.Exec(`
		INSERT INTO services (name, type, duration, price)
		VALUES (?, ?, ?, ?)
	`, s.Name, s.Type, s.Duration, s.Price)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func GetServices() ([]Service, error) {
	rows, err := db.Query(`
		SELECT id, name, type, duration, price, created_at
		FROM services ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var s Service
		err := rows.Scan(&s.ID, &s.Name, &s.Type, &s.Duration, &s.Price, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

func GetServiceByID(id int64) (*Service, error) {
	var s Service
	err := db.QueryRow(`
		SELECT id, name, type, duration, price, created_at
		FROM services WHERE id = ?
	`, id).Scan(&s.ID, &s.Name, &s.Type, &s.Duration, &s.Price, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Service) Update() error {
	if err := validateServiceType(s.Type); err != nil {
		return err
	}
	_, err := db.Exec(`
		UPDATE services SET name=?, type=?, duration=?, price=?
		WHERE id=?
	`, s.Name, s.Type, s.Duration, s.Price, s.ID)
	return err
}

func DeleteService(id int64) error {
	_, err := db.Exec("DELETE FROM services WHERE id=?", id)
	return err
}

func (b *Booking) Create() error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var techStatus string
	var skillsStr string
	err = tx.QueryRow("SELECT status, skills FROM technicians WHERE id = ?", b.TechnicianID).
		Scan(&techStatus, &skillsStr)
	if err != nil {
		return err
	}
	if techStatus != "在岗" {
		return &ValidationError{Message: "技师不在岗，无法预约"}
	}

	skills := stringsSplit(skillsStr, ",")
	hasSkill := false
	for _, skill := range skills {
		if skill == b.ServiceType {
			hasSkill = true
			break
		}
	}
	if !hasSkill {
		return &ValidationError{Message: "技师不擅长该项目类型"}
	}

	var count int
	err = tx.QueryRow(`
		SELECT COUNT(*) FROM bookings
		WHERE technician_id = ?
		AND status != '已完成'
		AND status != '已取消'
		AND (
			(date_time < ? AND end_time > ?)
			OR (date_time < ? AND end_time > ?)
			OR (date_time >= ? AND end_time <= ?)
		)
	`, b.TechnicianID, b.EndTime, b.DateTime, b.EndTime, b.DateTime, b.DateTime, b.EndTime).
		Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return &ValidationError{Message: "该技师此时间段已有预约"}
	}

	result, err := tx.Exec(`
		INSERT INTO bookings (customer_name, customer_phone, service_id, technician_id, 
			date_time, end_time, status, duration, price)
		VALUES (?, ?, ?, ?, ?, ?, '待服务', ?, ?)
	`, b.CustomerName, b.CustomerPhone, b.ServiceID, b.TechnicianID,
		b.DateTime, b.EndTime, b.Duration, b.Price)
	if err != nil {
		return err
	}

	b.ID, err = result.LastInsertId()
	if err != nil {
		return err
	}

	err = tx.Commit()
	return err
}

func GetBookings() ([]Booking, error) {
	rows, err := db.Query(`
		SELECT b.id, b.customer_name, b.customer_phone, b.service_id, s.name, s.type,
			b.technician_id, t.nickname, b.date_time, b.end_time, b.status, b.duration, b.price, b.created_at
		FROM bookings b
		LEFT JOIN services s ON b.service_id = s.id
		LEFT JOIN technicians t ON b.technician_id = t.id
		ORDER BY b.date_time DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []Booking
	for rows.Next() {
		var b Booking
		err := rows.Scan(&b.ID, &b.CustomerName, &b.CustomerPhone, &b.ServiceID,
			&b.ServiceName, &b.ServiceType, &b.TechnicianID, &b.TechnicianName,
			&b.DateTime, &b.EndTime, &b.Status, &b.Duration, &b.Price, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func GetBookingByID(id int64) (*Booking, error) {
	var b Booking
	err := db.QueryRow(`
		SELECT b.id, b.customer_name, b.customer_phone, b.service_id, s.name, s.type,
			b.technician_id, t.nickname, b.date_time, b.end_time, b.status, b.duration, b.price, b.created_at
		FROM bookings b
		LEFT JOIN services s ON b.service_id = s.id
		LEFT JOIN technicians t ON b.technician_id = t.id
		WHERE b.id = ?
	`, id).Scan(&b.ID, &b.CustomerName, &b.CustomerPhone, &b.ServiceID,
		&b.ServiceName, &b.ServiceType, &b.TechnicianID, &b.TechnicianName,
		&b.DateTime, &b.EndTime, &b.Status, &b.Duration, &b.Price, &b.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func ConfirmBooking(id int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var status string
	err = tx.QueryRow("SELECT status FROM bookings WHERE id = ?", id).Scan(&status)
	if err != nil {
		return err
	}
	if status != "待服务" {
		return &ValidationError{Message: "只有待服务状态的预约才能确认"}
	}

	_, err = tx.Exec("UPDATE bookings SET status = '服务中' WHERE id = ?", id)
	if err != nil {
		return err
	}

	err = tx.Commit()
	return err
}

func CompleteBooking(id int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	var status string
	err = tx.QueryRow("SELECT status FROM bookings WHERE id = ?", id).Scan(&status)
	if err != nil {
		return err
	}
	if status != "服务中" {
		return &ValidationError{Message: "只有服务中状态的预约才能结束"}
	}

	_, err = tx.Exec("UPDATE bookings SET status = '已完成' WHERE id = ?", id)
	if err != nil {
		return err
	}

	err = tx.Commit()
	return err
}

func GetMonthlyStats(year, month int) ([]MonthlyStats, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02 15:04:05")
	endDate := time.Date(year, time.Month(month+1), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02 15:04:05")

	rows, err := db.Query(`
		SELECT s.type, COUNT(*) as count, SUM(b.price) as total_income
		FROM bookings b
		LEFT JOIN services s ON b.service_id = s.id
		WHERE b.status = '已完成'
		AND b.date_time >= ? AND b.date_time < ?
		GROUP BY s.type
		ORDER BY count DESC
	`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []MonthlyStats
	for rows.Next() {
		var st MonthlyStats
		err := rows.Scan(&st.Type, &st.Count, &st.TotalIncome)
		if err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, nil
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

var validLevels = map[string]bool{
	"初级": true,
	"中级": true,
	"高级": true,
	"资深": true,
}

var validServiceTypes = map[string]bool{
	"推拿": true,
	"足疗": true,
	"颈肩": true,
	"全身": true,
	"头部": true,
}

func validateLevel(level string) error {
	if !validLevels[level] {
		return &ValidationError{Message: "无效的技师级别，可选值：初级、中级、高级、资深"}
	}
	return nil
}

func validateServiceType(serviceType string) error {
	if !validServiceTypes[serviceType] {
		return &ValidationError{Message: "无效的项目类型，可选值：推拿、足疗、颈肩、全身、头部"}
	}
	return nil
}

func stringsJoin(arr []string, sep string) string {
	if len(arr) == 0 {
		return ""
	}
	result := arr[0]
	for i := 1; i < len(arr); i++ {
		result += sep + arr[i]
	}
	return result
}

func stringsSplit(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	if start <= len(s) {
		result = append(result, s[start:])
	}
	return result
}
