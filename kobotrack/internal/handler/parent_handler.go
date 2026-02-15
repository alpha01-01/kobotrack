package handler

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/middleware"
	"KoboTC/internal/repository"
	"KoboTC/internal/service"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type ParentHandler struct {
	parentAuth  *service.ParentAuthService
	studentSvc  *service.StudentService
	allocRepo   *repository.AllocationRepository
	ledgerRepo  *repository.LedgerRepository
	whatsappSvc *service.WhatsAppService
	paymentGate *service.PaymentGatewayService
	pdfService  *service.PDFService
	paymentSvc  *service.PaymentService
	chargeSvc   *service.ChargeService
}

func NewParentHandler(
	parentAuth *service.ParentAuthService,
	studentSvc *service.StudentService,
	allocRepo *repository.AllocationRepository,
	ledgerRepo *repository.LedgerRepository,
	whatsappSvc *service.WhatsAppService,
	paymentGate *service.PaymentGatewayService,
	pdfService *service.PDFService,
	paymentSvc *service.PaymentService,
	chargeSvc *service.ChargeService,
) *ParentHandler {
	return &ParentHandler{
		parentAuth:  parentAuth,
		studentSvc:  studentSvc,
		allocRepo:   allocRepo,
		ledgerRepo:  ledgerRepo,
		whatsappSvc: whatsappSvc,
		paymentGate: paymentGate,
		pdfService:  pdfService,
		paymentSvc:  paymentSvc,
		chargeSvc:   chargeSvc,
	}
}

func (h *ParentHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrganizationCode string `json:"organization_code"`
		ParentPhone      string `json:"parent_phone"`
		StudentID        string `json:"student_id"`
		AccountCode      string `json:"account_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	inferredOrg := inferOrganizationCodeFromHost(r.Host)
	if inferredOrg != "" {
		// In tenant-hosted environments, host mapping is authoritative.
		req.OrganizationCode = inferredOrg
	} else if strings.TrimSpace(req.OrganizationCode) == "" {
		req.OrganizationCode = inferredOrg
	}
	if req.OrganizationCode == "" || req.ParentPhone == "" {
		respondError(w, http.StatusBadRequest, "organization_code and parent_phone are required")
		return
	}

	accountCode := req.AccountCode
	if accountCode == "" {
		accountCode = req.StudentID // backward compatibility
	}

	resp, err := h.parentAuth.Login(req.OrganizationCode, req.ParentPhone, accountCode)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

func (h *ParentHandler) PortalContext(w http.ResponseWriter, r *http.Request) {
	inferredOrg := inferOrganizationCodeFromHost(r.Host)
	orgCode := r.URL.Query().Get("organization_code")
	if inferredOrg != "" {
		orgCode = inferredOrg
	} else if strings.TrimSpace(orgCode) == "" {
		orgCode = inferredOrg
	}
	if orgCode == "" {
		respondError(w, http.StatusBadRequest, "organization_code is required")
		return
	}

	school, err := h.parentAuth.ResolveOrganization(orgCode)
	if err != nil {
		respondError(w, http.StatusNotFound, "Organization not found")
		return
	}

	isBusiness := school.OrganizationType == "business"
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"organization_code":  school.SchoolID,
		"organization_name":  school.Name,
		"organization_type":  school.OrganizationType,
		"portal_title":       map[bool]string{true: "Customer Portal", false: "Parent Portal"}[isBusiness],
		"contact_label":      map[bool]string{true: "Customer phone", false: "Parent phone"}[isBusiness],
		"account_label":      map[bool]string{true: "Customer ID", false: "Student ID"}[isBusiness],
		"detected_from_host": strings.TrimSpace(r.URL.Query().Get("organization_code")) == "" && inferOrganizationCodeFromHost(r.Host) != "",
	})
}

func inferOrganizationCodeFromHost(host string) string {
	h := strings.TrimSpace(host)
	if h == "" {
		return ""
	}
	if strings.Contains(h, ":") {
		if parsedHost, _, err := net.SplitHostPort(h); err == nil {
			h = parsedHost
		}
	}
	h = strings.ToLower(strings.TrimSpace(h))
	if h == "" || h == "localhost" || h == "127.0.0.1" {
		return ""
	}

	parts := strings.Split(h, ".")
	if len(parts) < 2 {
		return ""
	}

	reserved := map[string]struct{}{
		"": {}, "www": {}, "app": {}, "api": {}, "portal": {}, "staff": {},
	}

	var candidates []string
	if parts[len(parts)-1] == "localhost" {
		candidates = parts[:len(parts)-1]
	} else {
		if len(parts) < 3 {
			return ""
		}
		candidates = parts[:len(parts)-2]
	}
	if len(candidates) == 0 {
		return ""
	}

	// Use the right-most non-reserved subdomain as tenant key.
	for i := len(candidates) - 1; i >= 0; i-- {
		c := strings.TrimSpace(candidates[i])
		if _, skip := reserved[c]; skip {
			continue
		}
		return c
	}
	return ""
}

func (h *ParentHandler) resolveScopedStudent(parent *middleware.ParentContext, requestedID int) (*domain.StudentBalance, error) {
	base, err := h.studentSvc.GetStudentByIDAndParentPhone(parent.StudentID, parent.ParentPhone)
	if err != nil {
		return nil, fmt.Errorf("unauthorized")
	}
	targetID := parent.StudentID
	if requestedID > 0 {
		targetID = requestedID
	}
	target, err := h.studentSvc.GetStudentByIDAndParentPhone(targetID, parent.ParentPhone)
	if err != nil {
		return nil, fmt.Errorf("unauthorized")
	}
	if target.SchoolID != base.SchoolID {
		return nil, fmt.Errorf("unauthorized")
	}
	return target, nil
}

func (h *ParentHandler) Me(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}
	student, err := h.resolveScopedStudent(parent, studentID)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	students, err := h.studentSvc.ListByParentPhoneAndSchool(parent.ParentPhone, student.SchoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to load students")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"student":  student,
		"students": students,
		"balance":  student.Balance,
	})
}

func (h *ParentHandler) Payments(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}
	if _, err := h.resolveScopedStudent(parent, studentID); err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	records, err := h.allocRepo.ListParentPaymentsByStudentID(studentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, records)
}

func (h *ParentHandler) Receipts(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}
	if _, err := h.resolveScopedStudent(parent, studentID); err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	records, err := h.allocRepo.ListParentPaymentsByStudentID(studentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type receiptRow struct {
		AllocationDBID int       `json:"allocation_db_id"`
		AllocationID   string    `json:"allocation_id"`
		Amount         float64   `json:"amount"`
		AllocatedAt    time.Time `json:"allocated_at"`
		PaymentDate    time.Time `json:"payment_date"`
		TransactionRef string    `json:"transaction_ref"`
		Provider       string    `json:"provider"`
		Description    string    `json:"description"`
		Term           string    `json:"term"`
		ReceiptURL     string    `json:"receipt_url"`
	}

	out := make([]receiptRow, 0, len(records))
	for _, rcd := range records {
		out = append(out, receiptRow{
			AllocationDBID: rcd.AllocationDBID,
			AllocationID:   rcd.AllocationID,
			Amount:         rcd.Amount,
			AllocatedAt:    rcd.AllocatedAt,
			PaymentDate:    rcd.PaymentDate,
			TransactionRef: rcd.TransactionRef,
			Provider:       rcd.Provider,
			Description:    rcd.Description,
			Term:           rcd.Term,
			ReceiptURL:     fmt.Sprintf("/api/parent/receipts/%d", rcd.AllocationDBID),
		})
	}

	respondJSON(w, http.StatusOK, out)
}

func (h *ParentHandler) RequestStatement(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}

	student, err := h.resolveScopedStudent(parent, studentID)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	records, err := h.allocRepo.ListParentPaymentsByStudentID(studentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to load payments")
		return
	}

	balance, err := h.ledgerRepo.GetBalance(studentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to load balance")
		return
	}

	msg := fmt.Sprintf("Statement for %s %s\nBalance: GH₵%.2f\n\nRecent Payments:\n",
		student.FirstName, student.LastName, balance)

	count := 0
	for _, rcd := range records {
		msg += fmt.Sprintf("GH₵%.2f - %s (%s)\n",
			rcd.Amount, rcd.PaymentDate.Format("02 Jan 2006"), rcd.Description)
		count++
		if count >= 5 {
			break
		}
	}
	if count == 0 {
		msg += "No payments found."
	}

	if err := h.whatsappSvc.SendMessage(parent.ParentPhone, msg); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Statement sent via WhatsApp"})
}

func (h *ParentHandler) InitiatePayment(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}

	student, err := h.resolveScopedStudent(parent, studentID)
	if err != nil {
		respondError(w, http.StatusForbidden, "Student not found")
		return
	}

	var req struct {
		Amount      float64 `json:"amount"`
		Description string  `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.Amount <= 0 {
		respondError(w, http.StatusBadRequest, "amount must be positive")
		return
	}
	if req.Description == "" {
		req.Description = fmt.Sprintf("School fees - %s %s", student.FirstName, student.LastName)
	}

	reference := fmt.Sprintf("KOBOP-%d-%d-%d", student.SchoolID, studentID, time.Now().Unix())
	resp, err := h.paymentGate.InitiatePayment(service.InitiatePaymentRequest{
		Amount:         req.Amount,
		Reference:      reference,
		Description:    req.Description,
		CustomerMobile: parent.ParentPhone,
	})
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"checkout_url": resp.CheckoutURL,
		"reference":    resp.Reference,
	})
}

func (h *ParentHandler) ReceiptByID(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	vars := mux.Vars(r)
	allocationID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid receipt ID")
		return
	}
	allocation, err := h.allocRepo.GetByID(allocationID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Receipt not found")
		return
	}
	charge, err := h.chargeSvc.GetCharge(allocation.ChargeID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Receipt not found")
		return
	}
	if _, err := h.resolveScopedStudent(parent, charge.StudentID); err != nil {
		respondError(w, http.StatusForbidden, "Not allowed to view this receipt")
		return
	}
	payment, err := h.paymentSvc.GetPayment(allocation.PaymentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to load receipt")
		return
	}
	student, _ := h.studentSvc.GetStudent(charge.StudentID)
	studentName := "Student"
	if student != nil {
		studentName = student.FirstName + " " + student.LastName
	}
	balance := 0.0
	if student != nil {
		balance = student.Balance
	}
	receiptData := service.ReceiptData{
		ReceiptNumber: allocation.AllocationID,
		StudentName:   studentName,
		Amount:        allocation.Amount,
		PaymentDate:   payment.PaymentDate.Format("02 January 2006"),
		Reference:     payment.TransactionRef,
		Balance:       balance,
		SchoolName:    "Excellence Academy",
		SchoolAddress: "Accra, Ghana",
	}
	html, err := h.pdfService.GenerateReceipt(receiptData)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate receipt")
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=receipt-%s.html", allocation.AllocationID))
	w.Write(html)
}

func (h *ParentHandler) StatementPDF(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	studentID := parent.StudentID
	if q := r.URL.Query().Get("student_id"); q != "" {
		if id, err := strconv.Atoi(q); err == nil {
			studentID = id
		}
	}
	student, err := h.resolveScopedStudent(parent, studentID)
	if err != nil {
		respondError(w, http.StatusForbidden, "Student not found")
		return
	}

	records, err := h.allocRepo.ListParentPaymentsByStudentID(studentID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	balance, _ := h.ledgerRepo.GetBalance(studentID)
	studentName := "Student"
	if student != nil {
		studentName = student.FirstName + " " + student.LastName
	}

	rows := make([]service.StatementRow, 0, len(records))
	for _, r := range records {
		rows = append(rows, service.StatementRow{
			Amount:         r.Amount,
			PaymentDate:    r.PaymentDate,
			Description:    r.Description,
			TransactionRef: r.TransactionRef,
			Provider:       r.Provider,
		})
	}
	html, err := h.pdfService.GenerateStatementHTML(studentName, balance, rows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate statement")
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Disposition", "inline; filename=payment-statement.html")
	w.Write(html)
}

func (h *ParentHandler) StatementPDFAll(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	base, err := h.resolveScopedStudent(parent, parent.StudentID)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	students, err := h.studentSvc.ListByParentPhoneAndSchool(parent.ParentPhone, base.SchoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to load students")
		return
	}

	rows := make([]service.ParentStatementRow, 0)
	totalBalance := 0.0
	for _, s := range students {
		records, err := h.allocRepo.ListParentPaymentsByStudentID(s.ID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Failed to load payments")
			return
		}
		for _, r := range records {
			rows = append(rows, service.ParentStatementRow{
				StudentName:    fmt.Sprintf("%s %s", s.FirstName, s.LastName),
				Amount:         r.Amount,
				PaymentDate:    r.PaymentDate,
				Description:    r.Description,
				TransactionRef: r.TransactionRef,
				Provider:       r.Provider,
			})
		}
		if b, err := h.ledgerRepo.GetBalance(s.ID); err == nil {
			totalBalance += b
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].PaymentDate.After(rows[j].PaymentDate)
	})

	html, err := h.pdfService.GenerateParentPaymentHistoryHTML(parent.ParentPhone, totalBalance, rows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to generate statement")
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Disposition", "inline; filename=all-payment-history.html")
	w.Write(html)
}

func (h *ParentHandler) Logout(w http.ResponseWriter, r *http.Request) {
	parent := middleware.GetParentFromContext(r.Context())
	if parent == nil {
		respondError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if err := h.parentAuth.Logout(parent.Token); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to logout")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
}
