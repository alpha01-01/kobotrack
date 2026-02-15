package handler

import (
	"KoboTC/internal/export"
	"KoboTC/internal/middleware"
	"KoboTC/internal/service"
	"net/http"
	"strconv"
	"time"
)

type ReportHandler struct {
	reportService *service.ReportService
	exporter      *export.ExcelExporter
}

func NewReportHandler(rs *service.ReportService, ex *export.ExcelExporter) *ReportHandler {
	return &ReportHandler{reportService: rs, exporter: ex}
}

// resolveReportSchoolID returns the school ID to scope report data. Non-platform users always use their school; platform admins may pass ?school_id=N.
func resolveReportSchoolID(r *http.Request) int {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		return 0
	}
	if user.Role == "system_admin" {
		if idStr := r.URL.Query().Get("school_id"); idStr != "" {
			if id, err := strconv.Atoi(idStr); err == nil && id > 0 {
				return id
			}
		}
	}
	return user.SchoolID
}

// Payment summary
func (h *ReportHandler) GetPaymentSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	className := q.Get("class_name")
	term := q.Get("term")

	if startStr == "" || endStr == "" {
		respondError(w, http.StatusBadRequest, "start_date and end_date are required")
		return
	}

	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	filters := service.PaymentSummaryFilters{StartDate: start, EndDate: end, ClassName: className, Term: term, SchoolID: schoolID}
	rows, err := h.reportService.GeneratePaymentSummary(filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// summary
	total := 0.0
	for _, r := range rows {
		total += r.Amount
	}

	resp := map[string]interface{}{"report_type": "payment_summary", "filters": filters, "generated_at": time.Now().UTC(), "data": rows, "summary": map[string]interface{}{"total_payments": len(rows), "total_amount": total}}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportPaymentSummaryExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	className := q.Get("class_name")
	term := q.Get("term")

	start, _ := time.Parse("2006-01-02", startStr)
	end, _ := time.Parse("2006-01-02", endStr)
	schoolID := resolveReportSchoolID(r)
	filters := service.PaymentSummaryFilters{StartDate: start, EndDate: end, ClassName: className, Term: term, SchoolID: schoolID}
	rows, err := h.reportService.GeneratePaymentSummary(filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	buf, err := h.exporter.ExportPaymentSummary(rows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=payment_summary.xlsx")
	w.Write(buf.Bytes())
}

// Outstanding balances
func (h *ReportHandler) GetOutstandingBalances(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	className := q.Get("class_name")
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GenerateOutstandingBalances(className, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := map[string]interface{}{"report_type": "outstanding_balances", "generated_at": time.Now().UTC(), "data": rows}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportOutstandingBalancesExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	className := q.Get("class_name")
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GenerateOutstandingBalances(className, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	buf, err := h.exporter.ExportOutstandingBalances(rows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=outstanding_balances.xlsx")
	w.Write(buf.Bytes())
}

// Collection rate
func (h *ReportHandler) GetCollectionRate(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	term := q.Get("term")
	schoolID := resolveReportSchoolID(r)
	metrics, err := h.reportService.GetCollectionRate(term, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := map[string]interface{}{"report_type": "collection_rate", "term": term, "generated_at": time.Now().UTC(), "metrics": metrics}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportCollectionRateExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	term := q.Get("term")
	schoolID := resolveReportSchoolID(r)
	metrics, err := h.reportService.GetCollectionRate(term, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	buf, err := h.exporter.ExportCollectionRate(metrics)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=collection_rate.xlsx")
	w.Write(buf.Bytes())
}

// Reconciliation summary
func (h *ReportHandler) GetReconciliationSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	metrics, err := h.reportService.GetReconciliationSummary(start, end, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := map[string]interface{}{"report_type": "reconciliation_summary", "generated_at": time.Now().UTC(), "metrics": metrics}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportReconciliationSummaryExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	metrics, err := h.reportService.GetReconciliationSummary(start, end, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	buf, err := h.exporter.ExportReconciliationSummary(metrics)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=reconciliation_summary.xlsx")
	w.Write(buf.Bytes())
}

// Monthly collection report
func (h *ReportHandler) GetMonthlyCollection(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	groupBy := q.Get("group_by")
	if groupBy == "" {
		groupBy = "class"
	}
	if startStr == "" || endStr == "" {
		respondError(w, http.StatusBadRequest, "start_date and end_date are required")
		return
	}
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GenerateMonthlyCollection(start, end, groupBy, schoolID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	type viewRow struct {
		Month          string  `json:"month"`
		GroupLabel     string  `json:"group_label"`
		TotalCollected float64 `json:"total_collected"`
	}
	out := make([]viewRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, viewRow{
			Month:          r.Month.Format("2006-01"),
			GroupLabel:     r.GroupLabel,
			TotalCollected: r.TotalCollected,
		})
	}

	resp := map[string]interface{}{
		"report_type":  "collection_monthly",
		"group_by":     groupBy,
		"generated_at": time.Now().UTC(),
		"data":         out,
	}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportMonthlyCollectionExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	groupBy := q.Get("group_by")
	if groupBy == "" {
		groupBy = "class"
	}
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GenerateMonthlyCollection(start, end, groupBy, schoolID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	buf, err := h.exporter.ExportMonthlyCollection(rows, groupBy)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=collection_monthly.xlsx")
	w.Write(buf.Bytes())
}

// Payment trends
func (h *ReportHandler) GetPaymentTrends(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	if startStr == "" || endStr == "" {
		respondError(w, http.StatusBadRequest, "start_date and end_date are required")
		return
	}
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GeneratePaymentTrends(start, end, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type viewRow struct {
		Month          string  `json:"month"`
		TotalCollected float64 `json:"total_collected"`
	}
	out := make([]viewRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, viewRow{
			Month:          r.Month.Format("2006-01"),
			TotalCollected: r.TotalCollected,
		})
	}

	resp := map[string]interface{}{
		"report_type":  "payment_trends",
		"generated_at": time.Now().UTC(),
		"data":         out,
	}
	respondJSON(w, http.StatusOK, resp)
}

func (h *ReportHandler) ExportPaymentTrendsExcel(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid start_date format")
		return
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid end_date format")
		return
	}
	schoolID := resolveReportSchoolID(r)
	rows, err := h.reportService.GeneratePaymentTrends(start, end, schoolID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	buf, err := h.exporter.ExportPaymentTrends(rows)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=payment_trends.xlsx")
	w.Write(buf.Bytes())
}
