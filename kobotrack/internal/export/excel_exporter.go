package export

import (
	"KoboTC/internal/service"
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

type ExcelExporter struct{}

func NewExcelExporter() *ExcelExporter { return &ExcelExporter{} }

func (e *ExcelExporter) ExportPaymentSummary(data []service.PaymentSummaryRow) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Payment Summary"
	f.NewSheet(sheet)
	headers := []string{"Student", "Class", "Date", "Amount", "Provider", "Charge Description", "Transaction Ref", "Sender Name", "Sender Phone"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for r, row := range data {
		rowIdx := r + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.StudentName)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.ClassName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), row.PaymentDate.Format("2006-01-02"))
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), row.Amount)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), row.Provider)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), row.ChargeDesc)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), row.TransactionRef)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), row.SenderName)
		f.SetCellValue(sheet, fmt.Sprintf("I%d", rowIdx), row.SenderPhone)
	}

	// summary
	total := 0.0
	for _, r := range data {
		total += r.Amount
	}
	f.SetCellValue(sheet, fmt.Sprintf("A%d", len(data)+3), "TOTAL")
	f.SetCellValue(sheet, fmt.Sprintf("D%d", len(data)+3), total)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}

func (e *ExcelExporter) ExportOutstandingBalances(data []service.OutstandingBalanceRow) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Outstanding Balances"
	f.NewSheet(sheet)
	headers := []string{"Student ID", "Student", "Class", "Parent Phone", "Total Charges", "Total Paid", "Outstanding", "Oldest Charge Date"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	for r, row := range data {
		rowIdx := r + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.StudentID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.StudentName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), row.ClassName)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowIdx), row.ParentPhone)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowIdx), row.TotalCharges)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowIdx), row.TotalPaid)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowIdx), row.Outstanding)
		if !row.OldestCharge.IsZero() {
			f.SetCellValue(sheet, fmt.Sprintf("H%d", rowIdx), row.OldestCharge.Format("2006-01-02"))
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}

func (e *ExcelExporter) ExportCollectionRate(metrics *service.CollectionRateMetrics) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Collection Rate"
	f.NewSheet(sheet)

	headers := []string{"Metric", "Value"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	rows := []struct {
		Label string
		Value interface{}
	}{
		{"Total Charges Amount", metrics.TotalChargesAmount},
		{"Total Collected", metrics.TotalCollected},
		{"Collection Rate (%)", metrics.CollectionRate},
		{"Total Students", metrics.TotalStudents},
		{"Students Paid In Full", metrics.StudentsPaidInFull},
		{"Students Partial Paid", metrics.StudentsPartialPaid},
		{"Students No Pay", metrics.StudentsNoPay},
		{"Average Balance", metrics.AverageBalance},
	}

	for i, row := range rows {
		rowIdx := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.Label)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.Value)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}

func (e *ExcelExporter) ExportReconciliationSummary(metrics *service.ReconciliationSummaryMetrics) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Reconciliation Summary"
	f.NewSheet(sheet)

	headers := []string{"Metric", "Value"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	rows := []struct {
		Label string
		Value interface{}
	}{
		{"Total Payments", metrics.TotalPayments},
		{"Matched Payments", metrics.MatchedPayments},
		{"Unmatched Payments", metrics.UnmatchedPayments},
		{"Match Rate (%)", metrics.MatchRate},
		{"Average Confidence Score", metrics.AverageConfidenceScore},
		{"Total Amount", metrics.TotalAmount},
		{"Matched Amount", metrics.MatchedAmount},
		{"Unmatched Amount", metrics.UnmatchedAmount},
	}

	for i, row := range rows {
		rowIdx := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.Label)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.Value)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}

func (e *ExcelExporter) ExportMonthlyCollection(data []service.MonthlyCollectionRow, groupBy string) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Monthly Collection"
	f.NewSheet(sheet)

	groupLabel := "Group"
	switch groupBy {
	case "class":
		groupLabel = "Class"
	case "term":
		groupLabel = "Term"
	case "student":
		groupLabel = "Student"
	}

	headers := []string{"Month", groupLabel, "Total Collected"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for r, row := range data {
		rowIdx := r + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.Month.Format("2006-01"))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.GroupLabel)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowIdx), row.TotalCollected)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}

func (e *ExcelExporter) ExportPaymentTrends(data []service.PaymentTrendRow) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "Payment Trends"
	f.NewSheet(sheet)

	headers := []string{"Month", "Total Collected"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	for r, row := range data {
		rowIdx := r + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowIdx), row.Month.Format("2006-01"))
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowIdx), row.TotalCollected)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &buf, nil
}
