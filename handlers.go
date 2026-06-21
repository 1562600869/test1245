package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func parseID(r *http.Request) (int64, error) {
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return 0, nil
	}
	return strconv.ParseInt(parts[len(parts)-1], 10, 64)
}

func TechnicianHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/api/technicians" {
			listTechnicians(w, r)
		} else {
			getTechnician(w, r)
		}
	case http.MethodPost:
		createTechnician(w, r)
	case http.MethodPut:
		updateTechnician(w, r)
	case http.MethodDelete:
		deleteTechnician(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func listTechnicians(w http.ResponseWriter, r *http.Request) {
	technicians, err := GetTechnicians()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, technicians)
}

func getTechnician(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}
	technician, err := GetTechnicianByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "技师不存在")
		return
	}
	respondJSON(w, http.StatusOK, technician)
}

func createTechnician(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "读取请求失败")
		return
	}
	defer r.Body.Close()

	var t Technician
	if err := json.Unmarshal(body, &t); err != nil {
		respondError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if t.Nickname == "" || t.Phone == "" || len(t.Skills) == 0 || t.Level == "" {
		respondError(w, http.StatusBadRequest, "请填写完整信息")
		return
	}

	if t.Status == "" {
		t.Status = "在岗"
	}

	if err := t.Create(); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, t)
}

func updateTechnician(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "读取请求失败")
		return
	}
	defer r.Body.Close()

	var t Technician
	if err := json.Unmarshal(body, &t); err != nil {
		respondError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	t.ID = id
	if err := t.Update(); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, t)
}

func deleteTechnician(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	if err := DeleteTechnician(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}

func ServiceHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/api/services" {
			listServices(w, r)
		} else {
			getService(w, r)
		}
	case http.MethodPost:
		createService(w, r)
	case http.MethodPut:
		updateService(w, r)
	case http.MethodDelete:
		deleteService(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func listServices(w http.ResponseWriter, r *http.Request) {
	services, err := GetServices()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, services)
}

func getService(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}
	service, err := GetServiceByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "项目不存在")
		return
	}
	respondJSON(w, http.StatusOK, service)
}

func createService(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "读取请求失败")
		return
	}
	defer r.Body.Close()

	var s Service
	if err := json.Unmarshal(body, &s); err != nil {
		respondError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if s.Name == "" || s.Type == "" || s.Duration <= 0 || s.Price <= 0 {
		respondError(w, http.StatusBadRequest, "请填写完整信息")
		return
	}

	if err := s.Create(); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, s)
}

func updateService(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "读取请求失败")
		return
	}
	defer r.Body.Close()

	var s Service
	if err := json.Unmarshal(body, &s); err != nil {
		respondError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	s.ID = id
	if err := s.Update(); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, s)
}

func deleteService(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	if err := DeleteService(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "删除成功"})
}

func BookingHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/api/bookings" {
			listBookings(w, r)
		} else {
			getBooking(w, r)
		}
	case http.MethodPost:
		createBooking(w, r)
	default:
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func listBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := GetBookings()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, bookings)
}

func getBooking(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}
	booking, err := GetBookingByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "预约不存在")
		return
	}
	respondJSON(w, http.StatusOK, booking)
}

func createBooking(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, http.StatusBadRequest, "读取请求失败")
		return
	}
	defer r.Body.Close()

	var b Booking
	if err := json.Unmarshal(body, &b); err != nil {
		respondError(w, http.StatusBadRequest, "请求格式错误")
		return
	}

	if b.CustomerName == "" || b.CustomerPhone == "" || b.ServiceID == 0 || b.TechnicianID == 0 || b.DateTime == "" {
		respondError(w, http.StatusBadRequest, "请填写完整信息")
		return
	}

	service, err := GetServiceByID(b.ServiceID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "项目不存在")
		return
	}

	b.ServiceType = service.Type
	b.Duration = service.Duration
	b.Price = service.Price

	dt, err := time.ParseInLocation("2006-01-02 15:04:05", b.DateTime, time.Local)
	if err != nil {
		respondError(w, http.StatusBadRequest, "时间格式错误，请使用 YYYY-MM-DD HH:MM:SS")
		return
	}

	endTime := dt.Add(time.Duration(service.Duration) * time.Minute)
	b.EndTime = endTime.Format("2006-01-02 15:04:05")

	if err := b.Create(); err != nil {
		if ve, ok := err.(*ValidationError); ok {
			respondError(w, http.StatusBadRequest, ve.Message)
		} else {
			respondError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	b.ServiceName = service.Name
	respondJSON(w, http.StatusCreated, b)
}

func ConfirmBookingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	if err := ConfirmBooking(id); err != nil {
		if ve, ok := err.(*ValidationError); ok {
			respondError(w, http.StatusBadRequest, ve.Message)
		} else {
			respondError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "确认到店成功"})
}

func CompleteBookingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	id, err := parseID(r)
	if err != nil || id == 0 {
		respondError(w, http.StatusBadRequest, "无效的ID")
		return
	}

	if err := CompleteBooking(id); err != nil {
		if ve, ok := err.(*ValidationError); ok {
			respondError(w, http.StatusBadRequest, ve.Message)
		} else {
			respondError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "服务已结束"})
}

func StatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	yearStr := r.URL.Query().Get("year")
	monthStr := r.URL.Query().Get("month")

	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil {
			year = y
		}
	}

	if monthStr != "" {
		if m, err := strconv.Atoi(monthStr); err == nil && m >= 1 && m <= 12 {
			month = m
		}
	}

	stats, err := GetMonthlyStats(year, month)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"year":  year,
		"month": month,
		"data":  stats,
	})
}
