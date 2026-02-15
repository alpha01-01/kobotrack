package handler

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/logging"
	appmetrics "KoboTC/internal/metrics"
	"KoboTC/internal/middleware"
	"KoboTC/internal/repository"
	"KoboTC/internal/sentryutil"
	"KoboTC/internal/service"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/gorilla/mux"
)

type Handler struct {
	studentService        *service.StudentService
	chargeService         *service.ChargeService
	paymentService        *service.PaymentService
	reconciliationService *service.ReconciliationService
	smsService            *service.SMSService
	whatsappService       *service.WhatsAppService
	pdfService            *service.PDFService
	importService         *service.ImportService
	dashboardService      *service.DashboardService
	allocationRepo        *repository.AllocationRepository
	bulkService           *service.BulkService
	schoolService         *service.SchoolService
	auditRepo             *repository.AuditRepository
	webhookEventRepo      *repository.WebhookEventRepository
	hubtelWebhookSecret   string
}

func NewHandler(
	studentService *service.StudentService,
	chargeService *service.ChargeService,
	paymentService *service.PaymentService,
	reconciliationService *service.ReconciliationService,
	smsService *service.SMSService,
	whatsappService *service.WhatsAppService,
	pdfService *service.PDFService,
	importService *service.ImportService,
	dashboardService *service.DashboardService,
	allocationRepo *repository.AllocationRepository,
	bulkService *service.BulkService,
	schoolService *service.SchoolService,
	auditRepo *repository.AuditRepository,
	webhookEventRepo *repository.WebhookEventRepository,
	hubtelWebhookSecret string,
) *Handler {
	return &Handler{
		studentService:        studentService,
		chargeService:         chargeService,
		paymentService:        paymentService,
		reconciliationService: reconciliationService,
		smsService:            smsService,
		whatsappService:       whatsappService,
		pdfService:            pdfService,
		importService:         importService,
		dashboardService:      dashboardService,
		allocationRepo:        allocationRepo,
		bulkService:           bulkService,
		schoolService:         schoolService,
		auditRepo:             auditRepo,
		webhookEventRepo:      webhookEventRepo,
		hubtelWebhookSecret:   hubtelWebhookSecret,
	}
}

// ---------------------------------------------------------------------------
// Schools (multi-tenant)
// ---------------------------------------------------------------------------

func (h *Handler) ListSchools(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if user.Role != "system_admin" {
		school, err := h.schoolService.GetByID(user.SchoolID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, []domain.School{*school})
		return
	}

	activeOnly := r.URL.Query().Get("active_only") != "false"
	schools, err := h.schoolService.List(activeOnly)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, schools)
}

func (h *Handler) CreateSchool(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if user.Role != "system_admin" {
		respondError(w, http.StatusForbidden, "Only platform admin can create schools")
		return
	}
	var req struct {
		Name             string `json:"name"`
		ShortName        string `json:"short_name"`
		Address          string `json:"address"`
		Phone            string `json:"phone"`
		OrganizationType string `json:"organization_type"`
		LogoURL          string `json:"logo_url"`
		PrimaryColor     string `json:"primary_color"`
		SecondaryColor   string `json:"secondary_color"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	orgType := req.OrganizationType
	if orgType != "business" && orgType != "school" {
		orgType = "school"
	}
	school := &domain.School{
		Name:             req.Name,
		ShortName:        req.ShortName,
		Address:          req.Address,
		Phone:            req.Phone,
		OrganizationType: orgType,
		LogoURL:          strings.TrimSpace(req.LogoURL),
		PrimaryColor:     normalizeHexColor(req.PrimaryColor),
		SecondaryColor:   normalizeHexColor(req.SecondaryColor),
		IsActive:         true,
	}
	if err := h.schoolService.Create(school); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, school)
}

func (h *Handler) UpdateSchool(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if user.Role != "system_admin" {
		respondError(w, http.StatusForbidden, "Only platform admin can update schools")
		return
	}

	vars := mux.Vars(r)
	schoolID, err := strconv.Atoi(vars["id"])
	if err != nil || schoolID <= 0 {
		respondError(w, http.StatusBadRequest, "invalid school id")
		return
	}

	existing, err := h.schoolService.GetByID(schoolID)
	if err != nil {
		respondError(w, http.StatusNotFound, "school not found")
		return
	}

	var req struct {
		Name             string `json:"name"`
		ShortName        string `json:"short_name"`
		Address          string `json:"address"`
		Phone            string `json:"phone"`
		OrganizationType string `json:"organization_type"`
		LogoURL          string `json:"logo_url"`
		PrimaryColor     string `json:"primary_color"`
		SecondaryColor   string `json:"secondary_color"`
		IsActive         *bool  `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) != "" {
		existing.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.ShortName) != "" {
		existing.ShortName = strings.TrimSpace(req.ShortName)
	}
	if strings.TrimSpace(req.Address) != "" {
		existing.Address = strings.TrimSpace(req.Address)
	}
	if strings.TrimSpace(req.Phone) != "" {
		existing.Phone = strings.TrimSpace(req.Phone)
	}
	if strings.TrimSpace(req.OrganizationType) != "" {
		orgType := strings.TrimSpace(req.OrganizationType)
		if orgType != "business" && orgType != "school" {
			respondError(w, http.StatusBadRequest, "invalid organization_type")
			return
		}
		existing.OrganizationType = orgType
	}
	if strings.TrimSpace(req.LogoURL) != "" {
		existing.LogoURL = strings.TrimSpace(req.LogoURL)
	}
	if strings.TrimSpace(req.PrimaryColor) != "" {
		existing.PrimaryColor = normalizeHexColor(req.PrimaryColor)
	}
	if strings.TrimSpace(req.SecondaryColor) != "" {
		existing.SecondaryColor = normalizeHexColor(req.SecondaryColor)
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if existing.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	if err := h.schoolService.Update(existing); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, existing)
}

// ---------------------------------------------------------------------------
// Health
// ---------------------------------------------------------------------------

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// ---------------------------------------------------------------------------
// Dashboard
// ---------------------------------------------------------------------------

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	schoolID := user.SchoolID
	if user.Role == "system_admin" {
		schoolID = 0 // default: all schools
		if schoolIDStr := strings.TrimSpace(r.URL.Query().Get("school_id")); schoolIDStr != "" {
			id, err := strconv.Atoi(schoolIDStr)
			if err != nil || id <= 0 {
				respondError(w, http.StatusBadRequest, "invalid school_id")
				return
			}
			schoolID = id
		}
	}

	dashboard, err := h.dashboardService.GetDashboard(schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, dashboard)
}

// ---------------------------------------------------------------------------
// Students
// ---------------------------------------------------------------------------

func (h *Handler) CreateStudent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var student domain.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		logging.Logger.Warn("Failed to decode student",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	student.SchoolID = user.SchoolID

	logging.Logger.Info("Creating student",
		zap.String("first_name", student.FirstName),
		zap.String("last_name", student.LastName),
	)

	if err := h.studentService.CreateStudent(&student); err != nil {
		logging.Logger.Error("Failed to create student",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Student created successfully",
		zap.Int("student_id", student.ID),
	)
	respondJSON(w, http.StatusCreated, student)
}

func (h *Handler) GetStudent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid student ID")
		return
	}

	student, err := h.studentService.GetStudent(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if student.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	respondJSON(w, http.StatusOK, student)
}

func (h *Handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	students, err := h.studentService.ListStudents(user.SchoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, students)
}

func (h *Handler) UpdateStudent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid student ID")
		return
	}

	existing, err := h.studentService.GetStudent(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if existing.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	var student domain.Student
	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	student.ID = id
	if err := h.studentService.UpdateStudent(&student); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, student)
}

func (h *Handler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid student ID")
		return
	}

	existing, err := h.studentService.GetStudent(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if existing.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	if err := h.studentService.DeleteStudent(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Student deleted"})
}

func (h *Handler) BulkCreateStudents(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid CSV file")
		return
	}

	count := 0
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 5 {
			continue
		}

		student := domain.Student{
			SchoolID:    user.SchoolID,
			FirstName:   record[0],
			LastName:    record[1],
			ParentPhone: record[2],
			ClassName:   record[3],
			PhoneNumber: record[4],
		}

		if err := h.studentService.CreateStudent(&student); err == nil {
			count++
		}
	}

	respondJSON(w, http.StatusCreated, map[string]int{"imported": count})
}

// ---------------------------------------------------------------------------
// Charges
// ---------------------------------------------------------------------------

func (h *Handler) CreateCharge(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		StudentID     int     `json:"student_id"`
		Amount        float64 `json:"amount"`
		Description   string  `json:"description"`
		Term          string  `json:"term"`
		InvoiceNumber string  `json:"invoice_number"`
		DueDate       string  `json:"due_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logging.Logger.Warn("Failed to decode charge",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var dueDate *time.Time
	if req.DueDate != "" {
		parsed, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid due_date format, expected YYYY-MM-DD")
			return
		}
		dueDate = &parsed
	}

	charge := domain.Charge{
		StudentID:     req.StudentID,
		Amount:        req.Amount,
		Description:   req.Description,
		Term:          req.Term,
		InvoiceNumber: req.InvoiceNumber,
		DueDate:       dueDate,
	}
	// Ensure the student belongs to the user's school
	student, err := h.studentService.GetStudent(charge.StudentID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Student not found")
		return
	}
	if student.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	logging.Logger.Info("Creating charge",
		zap.Int("student_id", charge.StudentID),
		zap.Float64("amount", charge.Amount),
	)

	if err := h.chargeService.CreateCharge(&charge); err != nil {
		logging.Logger.Error("Failed to create charge",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Charge created successfully",
		zap.Int("charge_id", charge.ID),
	)
	respondJSON(w, http.StatusCreated, charge)
}

func (h *Handler) GetCharge(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid charge ID")
		return
	}

	charge, err := h.chargeService.GetCharge(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	student, err := h.studentService.GetStudent(charge.StudentID)
	if err != nil || student.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	respondJSON(w, http.StatusOK, charge)
}

func (h *Handler) ListCharges(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	charges, err := h.chargeService.ListCharges(user.SchoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, charges)
}

func (h *Handler) BulkCreateCharges(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid CSV file")
		return
	}

	var charges []domain.Charge
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 4 {
			continue
		}

		studentID, _ := strconv.Atoi(record[0])
		amount, _ := strconv.ParseFloat(record[1], 64)

		charges = append(charges, domain.Charge{
			StudentID:   studentID,
			Amount:      amount,
			Description: record[2],
			Term:        record[3],
		})
	}

	if err := h.chargeService.BulkCreateCharges(charges); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]int{"imported": len(charges)})
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

func (h *Handler) GetPayment(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	payment, err := h.paymentService.GetPayment(id)
	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}
	if payment.SchoolID != user.SchoolID {
		respondError(w, http.StatusForbidden, "Forbidden")
		return
	}

	respondJSON(w, http.StatusOK, payment)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	payments, err := h.paymentService.ListPayments(user.SchoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, payments)
}

func (h *Handler) ImportPayments(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	provider := r.FormValue("provider")
	logging.Logger.Info("Starting import for provider",
		zap.String("provider", provider),
	)

	file, _, err := r.FormFile("file")
	if err != nil {
		logging.Logger.Warn("File upload failed",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	var progress *service.ImportProgress

	switch provider {
	case "MTN":
		progress, err = h.importService.ImportMTNMoMo(file, user.SchoolID)
	case "VODAFONE":
		progress, err = h.importService.ImportVodafoneCash(file, user.SchoolID)
	case "AIRTELTIGO":
		progress, err = h.importService.ImportAirtelTigo(file, user.SchoolID)
	default:
		logging.Logger.Warn("Invalid provider",
			zap.String("provider", provider),
		)
		respondError(w, http.StatusBadRequest, "Invalid provider")
		return
	}

	if err != nil {
		logging.Logger.Error("Import failed",
			zap.Error(err),
			zap.String("endpoint", r.URL.Path),
			zap.String("action", "import_payments"),
			zap.String("provider", provider),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint": r.URL.Path,
			"action":   "import_payments",
			"provider": provider,
		})
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Import completed",
		zap.Int("imported", progress.Imported),
		zap.Int("skipped", progress.Skipped),
		zap.Int("failed", progress.Failed),
	)
	respondJSON(w, http.StatusOK, progress)
}

// ---------------------------------------------------------------------------
// Reconciliation
// ---------------------------------------------------------------------------

func (h *Handler) GetMatches(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	paymentID, err := strconv.Atoi(vars["paymentId"])
	if err != nil {
		logging.Logger.Warn("Invalid payment ID",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	logging.Logger.Info("Getting matches for payment",
		zap.Int("payment_id", paymentID),
	)

	matches, err := h.reconciliationService.GetMatches(paymentID)
	if err != nil {
		logging.Logger.Error("Error getting matches",
			zap.Error(err),
			zap.String("endpoint", r.URL.Path),
			zap.String("action", "get_matches"),
			zap.Int("payment_id", paymentID),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint":   r.URL.Path,
			"action":     "get_matches",
			"payment_id": paymentID,
		})
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Found matches for payment",
		zap.Int("count", len(matches)),
		zap.Int("payment_id", paymentID),
	)
	respondJSON(w, http.StatusOK, matches)
}

func (h *Handler) AllocatePayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PaymentID   int     `json:"payment_id"`
		ChargeID    int     `json:"charge_id"`
		Amount      float64 `json:"amount"`
		AllocatedBy string  `json:"allocated_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.reconciliationService.AllocatePayment(
		req.PaymentID, req.ChargeID, req.Amount, req.AllocatedBy,
	); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint":   r.URL.Path,
			"action":     "allocate_payment",
			"payment_id": req.PaymentID,
			"charge_id":  req.ChargeID,
		})
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	go h.notifyParentOfAllocation(req.ChargeID, req.Amount)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Payment allocated successfully"})
}

func (h *Handler) AllocatePaymentBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PaymentID   int    `json:"payment_id"`
		AllocatedBy string `json:"allocated_by"`
		Allocations []struct {
			ChargeID int     `json:"charge_id"`
			Amount   float64 `json:"amount"`
		} `json:"allocations"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.PaymentID == 0 || len(req.Allocations) == 0 {
		respondError(w, http.StatusBadRequest, "payment_id and allocations are required")
		return
	}
	if req.AllocatedBy == "" {
		req.AllocatedBy = "admin"
	}

	type allocError struct {
		ChargeID int    `json:"charge_id"`
		Error    string `json:"error"`
	}
	errors := []allocError{}
	allocated := 0

	for _, a := range req.Allocations {
		if a.Amount <= 0 {
			errors = append(errors, allocError{ChargeID: a.ChargeID, Error: "amount must be positive"})
			continue
		}
		if err := h.reconciliationService.AllocatePayment(req.PaymentID, a.ChargeID, a.Amount, req.AllocatedBy); err != nil {
			errors = append(errors, allocError{ChargeID: a.ChargeID, Error: err.Error()})
			continue
		}
		allocated++
		go h.notifyParentOfAllocation(a.ChargeID, a.Amount)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"allocated": allocated,
		"failed":    len(errors),
		"errors":    errors,
	})
}

func (h *Handler) AutoAllocatePayments(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Threshold   float64 `json:"threshold"`
		MaxPayments int     `json:"max_payments"`
		AllocatedBy string  `json:"allocated_by"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Threshold <= 0 {
		req.Threshold = 80
	}
	if req.AllocatedBy == "" {
		req.AllocatedBy = "system"
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	result, err := h.reconciliationService.AutoAllocate(user.SchoolID, req.Threshold, req.MaxPayments, req.AllocatedBy)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func (h *Handler) UnallocatePayment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AllocationID  int    `json:"allocation_id"`
		UnallocatedBy string `json:"unallocated_by"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logging.Logger.Warn("Failed to decode unallocation request",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	logging.Logger.Info("Unallocating allocation",
		zap.Int("allocation_id", req.AllocationID),
		zap.String("unallocated_by", req.UnallocatedBy),
	)

	if err := h.reconciliationService.UnallocatePayment(req.AllocationID, req.UnallocatedBy); err != nil {
		logging.Logger.Error("Failed to unallocate",
			zap.Error(err),
			zap.String("endpoint", r.URL.Path),
			zap.String("action", "unallocate_payment"),
			zap.Int("allocation_id", req.AllocationID),
		)
		sentryutil.CaptureError(err, map[string]interface{}{
			"endpoint":      r.URL.Path,
			"action":        "unallocate_payment",
			"allocation_id": req.AllocationID,
		})
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Allocation successfully reversed",
		zap.Int("allocation_id", req.AllocationID),
	)
	respondJSON(w, http.StatusOK, map[string]string{"message": "Payment unallocated successfully"})
}

// ---------------------------------------------------------------------------
// Allocations
// ---------------------------------------------------------------------------

func (h *Handler) GetAllocationsByPayment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	paymentID, err := strconv.Atoi(vars["paymentId"])
	if err != nil {
		logging.Logger.Warn("Invalid payment ID",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid payment ID")
		return
	}

	allocations, err := h.allocationRepo.GetByPaymentID(paymentID)
	if err != nil {
		logging.Logger.Error("Failed to get allocations",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, allocations)
}

func (h *Handler) GetAllocationsByCharge(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chargeID, err := strconv.Atoi(vars["chargeId"])
	if err != nil {
		logging.Logger.Warn("Invalid charge ID",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid charge ID")
		return
	}

	allocations, err := h.allocationRepo.GetByChargeID(chargeID)
	if err != nil {
		logging.Logger.Error("Failed to get allocations",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, allocations)
}

// ---------------------------------------------------------------------------
// Receipts  (fixed: now uses real allocation data)
// ---------------------------------------------------------------------------

func (h *Handler) GenerateReceipt(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	allocationID, err := strconv.Atoi(vars["allocationId"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid allocation ID")
		return
	}

	// Fetch the allocation
	allocation, err := h.allocationRepo.GetByID(allocationID)
	if err != nil {
		logging.Logger.Warn("Allocation not found",
			zap.Int("allocation_id", allocationID),
			zap.Error(err),
		)
		respondError(w, http.StatusNotFound, "Allocation not found")
		return
	}

	// Fetch the payment for transaction ref + date
	payment, err := h.paymentService.GetPayment(allocation.PaymentID)
	if err != nil {
		logging.Logger.Error("Payment not found",
			zap.Int("payment_id", allocation.PaymentID),
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, "Failed to load payment")
		return
	}

	// Fetch the charge → gives us student ID
	charge, err := h.chargeService.GetCharge(allocation.ChargeID)
	if err != nil {
		logging.Logger.Error("Charge not found",
			zap.Int("charge_id", allocation.ChargeID),
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, "Failed to load charge")
		return
	}

	// Fetch the student (with balance)
	student, err := h.studentService.GetStudent(charge.StudentID)
	if err != nil {
		logging.Logger.Error("Student not found",
			zap.Int("student_id", charge.StudentID),
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, "Failed to load student")
		return
	}

	receiptData := service.ReceiptData{
		ReceiptNumber: allocation.AllocationID,
		StudentName:   fmt.Sprintf("%s %s", student.FirstName, student.LastName),
		Amount:        allocation.Amount,
		PaymentDate:   payment.PaymentDate.Format("02 January 2006"),
		Reference:     payment.TransactionRef,
		Balance:       student.Balance,
		SchoolName:    "Excellence Academy",
		SchoolAddress: "Accra, Ghana",
	}

	html, err := h.pdfService.GenerateReceipt(receiptData)
	if err != nil {
		logging.Logger.Error("Receipt generation failed",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, "Receipt generation failed")
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=receipt-%s.html", allocation.AllocationID))
	w.Write(html)
}

// ---------------------------------------------------------------------------
// Bulk operations
// ---------------------------------------------------------------------------

func (h *Handler) BulkImportStudents(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		logging.Logger.Warn("File upload failed",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	logging.Logger.Info("Starting bulk student import")

	result, err := h.bulkService.ImportStudents(file, user.SchoolID)
	if err != nil {
		logging.Logger.Error("Bulk student import failed",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Bulk student import completed",
		zap.Int("success", result.Success),
		zap.Int("failed", result.Failed),
	)
	respondJSON(w, http.StatusOK, result)
}

func (h *Handler) BulkImportCharges(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		logging.Logger.Warn("File upload failed",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	logging.Logger.Info("Starting bulk charge import...")

	result, err := h.bulkService.ImportCharges(file, user.SchoolID)
	if err != nil {
		logging.Logger.Error("Bulk charge import failed",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Bulk charge import completed",
		zap.Int("success", result.Success),
		zap.Int("failed", result.Failed),
	)
	respondJSON(w, http.StatusOK, result)
}

func (h *Handler) BulkCreateChargesForClass(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		ClassName   string  `json:"class_name"`
		Description string  `json:"description"`
		Term        string  `json:"term"`
		Amount      float64 `json:"amount"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logging.Logger.Warn("Failed to decode request",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	logging.Logger.Info("Creating charges for class",
		zap.String("class_name", req.ClassName),
	)

	result, err := h.bulkService.BulkCreateChargesForClass(
		req.ClassName, req.Description, req.Term, req.Amount, user.SchoolID,
	)
	if err != nil {
		logging.Logger.Error("Bulk charge creation failed",
			zap.Error(err),
		)
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	logging.Logger.Info("Bulk charge creation completed",
		zap.Int("created", result.Success),
	)
	respondJSON(w, http.StatusOK, result)
}

func (h *Handler) ValidateStudentCSV(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		logging.Logger.Warn("File upload failed",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, "File upload failed")
		return
	}
	defer file.Close()

	logging.Logger.Info("Validating student CSV...")

	result, err := h.bulkService.ValidateStudentCSV(file)
	if err != nil {
		logging.Logger.Error("CSV validation failed",
			zap.Error(err),
		)
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	logging.Logger.Info("CSV validation completed",
		zap.Int("valid", result.Success),
		zap.Int("errors", result.Failed),
	)
	respondJSON(w, http.StatusOK, result)
}

// ---------------------------------------------------------------------------
// WhatsApp
// ---------------------------------------------------------------------------

func (h *Handler) WhatsAppWebhook(w http.ResponseWriter, r *http.Request) {
	var webhook struct {
		From string `json:"From"`
		Body string `json:"Body"`
	}

	if err := json.NewDecoder(r.Body).Decode(&webhook); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}

	response, err := h.whatsappService.ProcessMessage(webhook.From, webhook.Body)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.whatsappService.SendMessage(webhook.From, response); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Response sent"})
}

// ---------------------------------------------------------------------------
// Hubtel payment webhook (called when a parent completes MoMo payment)
// ---------------------------------------------------------------------------

// notifyParentOfAllocation sends a WhatsApp message to the parent when a payment is allocated to their child's charge.
func (h *Handler) notifyParentOfAllocation(chargeID int, amount float64) {
	charge, err := h.chargeService.GetCharge(chargeID)
	if err != nil {
		logging.Logger.Warn("notifyParentOfAllocation: get charge failed", zap.Int("charge_id", chargeID), zap.Error(err))
		return
	}
	student, err := h.studentService.GetStudent(charge.StudentID)
	if err != nil || student.ParentPhone == "" {
		return
	}
	msg := fmt.Sprintf("Your payment of GH₵%.2f has been applied to %s %s's fees. Outstanding balance: GH₵%.2f",
		amount, student.FirstName, student.LastName, student.Balance)
	if err := h.whatsappService.SendMessage(student.ParentPhone, msg); err != nil {
		logging.Logger.Warn("notifyParentOfAllocation: WhatsApp send failed", zap.String("phone", student.ParentPhone), zap.Error(err))
	}
}

func (h *Handler) HubtelPaymentWebhook(w http.ResponseWriter, r *http.Request) {
	ip := middleware.GetClientIP(r)
	reqID := middleware.GetRequestID(r.Context())
	if reqID == "" {
		reqID = strings.TrimSpace(r.Header.Get("X-Request-Id"))
	}

	if h.hubtelWebhookSecret != "" && !isValidWebhookSecret(r, h.hubtelWebhookSecret) {
		appmetrics.IncWebhookSignatureFailed()
		if h.auditRepo != nil {
			h.auditRepo.Log("hubtel_webhook_signature_failed", "hubtel-webhook", ip, map[string]interface{}{
				"endpoint":   r.URL.Path,
				"request_id": reqID,
			})
		}
		respondError(w, http.StatusUnauthorized, "Invalid webhook signature")
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		appmetrics.IncWebhookPayloadInvalid()
		respondError(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}

	var payload struct {
		ResponseCode string `json:"responseCode"`
		Data         struct {
			TransactionID        string  `json:"transactionId"`
			Amount               float64 `json:"amount"`
			CustomerMobileNumber string  `json:"customerMobileNumber"`
			ClientReference      string  `json:"clientReference"`
			Status               string  `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		appmetrics.IncWebhookPayloadInvalid()
		respondError(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}
	if payload.ResponseCode != "0000" && payload.Data.Status != "Success" {
		respondJSON(w, http.StatusOK, map[string]string{"message": "ignored"})
		return
	}
	txnID := payload.Data.TransactionID
	if txnID == "" {
		respondError(w, http.StatusBadRequest, "missing transactionId")
		return
	}

	if h.webhookEventRepo != nil {
		skip, err := h.webhookEventRepo.BeginAttempt("hubtel", txnID, reqID, ip, string(bodyBytes))
		if err != nil {
			appmetrics.IncWebhookProcessingFailed()
			respondError(w, http.StatusInternalServerError, "Failed to process payment")
			return
		}
		if skip {
			appmetrics.IncWebhookDuplicateIgnored()
			if h.auditRepo != nil {
				h.auditRepo.Log("hubtel_webhook_duplicate_ignored", "hubtel-webhook", ip, map[string]interface{}{
					"transaction_id": txnID,
					"request_id":     reqID,
				})
			}
			respondJSON(w, http.StatusOK, map[string]string{"message": "duplicate callback ignored"})
			return
		}
	}

	// Global replay protection: if this transaction_ref is already recorded for any school,
	// treat callback as idempotent success.
	exists, err := h.paymentService.ExistsByTransactionRefAnySchool(txnID)
	if err != nil {
		appmetrics.IncWebhookProcessingFailed()
		logging.Logger.Error("Hubtel webhook: duplicate check failed", zap.Error(err), zap.String("txn", txnID))
		if h.webhookEventRepo != nil {
			_ = h.webhookEventRepo.MarkFailed("hubtel", txnID, err.Error())
		}
		respondError(w, http.StatusInternalServerError, "Failed to process payment")
		return
	}
	if exists {
		appmetrics.IncWebhookDuplicateIgnored()
		if h.webhookEventRepo != nil {
			_ = h.webhookEventRepo.MarkProcessed("hubtel", txnID)
		}
		if h.auditRepo != nil {
			h.auditRepo.Log("hubtel_webhook_duplicate_ignored", "hubtel-webhook", ip, map[string]interface{}{
				"transaction_id": txnID,
				"request_id":     reqID,
			})
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "duplicate callback ignored"})
		return
	}
	// Parse school ID from client reference (KOBOP-schoolID-studentID-timestamp) or default to 1
	schoolID := 1
	if ref := payload.Data.ClientReference; len(ref) > 0 {
		parts := strings.Split(ref, "-")
		if len(parts) >= 2 {
			if id, err := strconv.Atoi(parts[1]); err == nil && id > 0 {
				schoolID = id
			}
		}
	}
	payment := &domain.Payment{
		SchoolID:       schoolID,
		TransactionRef: txnID,
		Amount:         payload.Data.Amount,
		SenderPhone:    payload.Data.CustomerMobileNumber,
		Reference:      payload.Data.ClientReference,
		Provider:       "MTN",
		PaymentDate:    time.Now(),
		Status:         "unmatched",
		ImportBatch:    "hubtel-webhook",
	}
	if err := h.paymentService.CreatePayment(payment); err != nil {
		appmetrics.IncWebhookProcessingFailed()
		logging.Logger.Error("Hubtel webhook: create payment failed", zap.Error(err), zap.String("txn", txnID))
		if h.webhookEventRepo != nil {
			_ = h.webhookEventRepo.MarkFailed("hubtel", txnID, err.Error())
		}
		respondError(w, http.StatusInternalServerError, "Failed to record payment")
		return
	}
	if h.webhookEventRepo != nil {
		_ = h.webhookEventRepo.MarkProcessed("hubtel", txnID)
	}
	appmetrics.IncWebhookProcessed()
	if h.auditRepo != nil {
		h.auditRepo.Log("hubtel_webhook_processed", "hubtel-webhook", ip, map[string]interface{}{
			"transaction_id": txnID,
			"school_id":      schoolID,
			"amount":         payload.Data.Amount,
			"request_id":     reqID,
		})
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

func extractWebhookSecret(r *http.Request) string {
	if r == nil {
		return ""
	}
	sig := strings.TrimSpace(r.Header.Get("X-Hubtel-Signature"))
	if sig != "" {
		return sig
	}

	sig = strings.TrimSpace(r.Header.Get("X-Webhook-Secret"))
	if sig != "" {
		return sig
	}

	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func isValidWebhookSecret(r *http.Request, expected string) bool {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return true
	}
	return extractWebhookSecret(r) == expected
}

func normalizeHexColor(input string) string {
	c := strings.TrimSpace(input)
	if c == "" {
		return ""
	}
	if len(c) != 7 || c[0] != '#' {
		return ""
	}
	for i := 1; i < len(c); i++ {
		if !isHexChar(c[i]) {
			return ""
		}
	}
	return strings.ToUpper(c)
}

func isHexChar(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
