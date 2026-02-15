package service

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

type PDFService struct{}

func NewPDFService() *PDFService {
	return &PDFService{}
}

// StatementRow is one row for the combined statement HTML.
type StatementRow struct {
	Amount         float64
	PaymentDate    time.Time
	Description    string
	TransactionRef string
	Provider       string
}

type ParentStatementRow struct {
	StudentName    string
	Amount         float64
	PaymentDate    time.Time
	Description    string
	TransactionRef string
	Provider       string
}

type ReceiptData struct {
	ReceiptNumber string
	StudentName   string
	Amount        float64
	PaymentDate   string
	Reference     string
	Balance       float64
	SchoolName    string
	SchoolAddress string
}

func (s *PDFService) GenerateReceipt(data ReceiptData) ([]byte, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
<style>
body { font-family: Arial; margin: 40px; }
.header { text-align: center; margin-bottom: 30px; }
.school-name { font-size: 24px; font-weight: bold; }
.receipt-title { font-size: 20px; margin-top: 10px; }
.details { margin: 20px 0; }
.row { display: flex; margin: 10px 0; }
.label { font-weight: bold; width: 150px; }
.footer { margin-top: 50px; text-align: center; font-size: 12px; color: #666; }
</style>
</head>
<body>
<div class="header">
<div class="school-name">{{.SchoolName}}</div>
<div>{{.SchoolAddress}}</div>
<div class="receipt-title">PAYMENT RECEIPT</div>
</div>
<div class="details">
<div class="row"><span class="label">Receipt No:</span><span>{{.ReceiptNumber}}</span></div>
<div class="row"><span class="label">Student:</span><span>{{.StudentName}}</span></div>
<div class="row"><span class="label">Amount Paid:</span><span>GH₵ {{.Amount}}</span></div>
<div class="row"><span class="label">Payment Date:</span><span>{{.PaymentDate}}</span></div>
<div class="row"><span class="label">Reference:</span><span>{{.Reference}}</span></div>
<div class="row"><span class="label">Balance:</span><span>GH₵ {{.Balance}}</span></div>
</div>
<div class="footer">
<p>Generated on ` + time.Now().Format("02 Jan 2006 15:04") + `</p>
<p>This is a computer-generated receipt</p>
</div>
</body>
</html>
`

	t, err := template.New("receipt").Parse(tmpl)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// GenerateStatementHTML produces a single HTML document with all payment rows for the student (for print/save as PDF).
func (s *PDFService) GenerateStatementHTML(studentName string, balance float64, rows []StatementRow) ([]byte, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<style>
body { font-family: Arial, sans-serif; margin: 40px; }
.header { text-align: center; margin-bottom: 24px; }
.school-name { font-size: 22px; font-weight: bold; }
.title { font-size: 18px; margin-top: 8px; }
.summary { margin: 20px 0; padding: 12px; background: #f5f5f5; border-radius: 6px; }
table { width: 100%; border-collapse: collapse; margin-top: 16px; }
th, td { border: 1px solid #ddd; padding: 10px; text-align: left; }
th { background: #e5e5e5; }
.footer { margin-top: 32px; text-align: center; font-size: 12px; color: #666; }
.receipt-block { margin: 24px 0; padding: 16px; border: 1px solid #ddd; border-radius: 6px; page-break-inside: avoid; }
</style>
</head>
<body>
<div class="header">
  <div class="school-name">Excellence Academy</div>
  <div>Accra, Ghana</div>
  <div class="title">Payment Statement</div>
</div>
<div class="summary">
  <strong>Student:</strong> {{.StudentName}} &nbsp;|&nbsp; <strong>Outstanding Balance:</strong> GH₵ {{.Balance}}
</div>
<table>
  <thead>
    <tr><th>Date</th><th>Description</th><th>Amount</th><th>Provider</th><th>Transaction Ref</th></tr>
  </thead>
  <tbody>
    {{range .Rows}}
    <tr>
      <td>{{.PaymentDate}}</td>
      <td>{{.Description}}</td>
      <td>GH₵ {{.Amount}}</td>
      <td>{{.Provider}}</td>
      <td>{{.TransactionRef}}</td>
    </tr>
    {{end}}
  </tbody>
</table>
<div class="footer">
  <p>Generated on {{.GeneratedAt}}</p>
  <p>You can print this page or save as PDF from your browser (Print → Save as PDF).</p>
</div>
</body>
</html>
`
	data := struct {
		StudentName string
		Balance     string
		Rows        []struct {
			PaymentDate    string
			Description    string
			Amount         string
			TransactionRef string
			Provider       string
		}
		GeneratedAt string
	}{
		StudentName: studentName,
		Balance:     fmt.Sprintf("%.2f", balance),
		GeneratedAt: time.Now().Format("02 Jan 2006 15:04"),
	}
	for _, r := range rows {
		data.Rows = append(data.Rows, struct {
			PaymentDate    string
			Description    string
			Amount         string
			TransactionRef string
			Provider       string
		}{
			r.PaymentDate.Format("02 Jan 2006"),
			r.Description,
			fmt.Sprintf("%.2f", r.Amount),
			r.TransactionRef,
			r.Provider,
		})
	}

	t, err := template.New("statement").Parse(tmpl)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateParentPaymentHistoryHTML returns one statement document that includes payments across all linked children.
func (s *PDFService) GenerateParentPaymentHistoryHTML(parentPhone string, totalBalance float64, rows []ParentStatementRow) ([]byte, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<style>
body { font-family: Arial, sans-serif; margin: 40px; }
.header { text-align: center; margin-bottom: 24px; }
.school-name { font-size: 22px; font-weight: bold; }
.title { font-size: 18px; margin-top: 8px; }
.summary { margin: 20px 0; padding: 12px; background: #f5f5f5; border-radius: 6px; }
table { width: 100%; border-collapse: collapse; margin-top: 16px; }
th, td { border: 1px solid #ddd; padding: 10px; text-align: left; }
th { background: #e5e5e5; }
.footer { margin-top: 32px; text-align: center; font-size: 12px; color: #666; }
</style>
</head>
<body>
<div class="header">
  <div class="school-name">Excellence Academy</div>
  <div>Accra, Ghana</div>
  <div class="title">Parent Payment History (All Children)</div>
</div>
<div class="summary">
  <strong>Parent Contact:</strong> {{.ParentPhone}} &nbsp;|&nbsp; <strong>Total Outstanding Balance:</strong> GHâ‚µ {{.Balance}}
</div>
<table>
  <thead>
    <tr><th>Date</th><th>Child</th><th>Description</th><th>Amount</th><th>Provider</th><th>Transaction Ref</th></tr>
  </thead>
  <tbody>
    {{range .Rows}}
    <tr>
      <td>{{.PaymentDate}}</td>
      <td>{{.StudentName}}</td>
      <td>{{.Description}}</td>
      <td>GHâ‚µ {{.Amount}}</td>
      <td>{{.Provider}}</td>
      <td>{{.TransactionRef}}</td>
    </tr>
    {{end}}
  </tbody>
</table>
<div class="footer">
  <p>Generated on {{.GeneratedAt}}</p>
  <p>You can print this page or save as PDF from your browser (Print â†’ Save as PDF).</p>
</div>
</body>
</html>
`

	data := struct {
		ParentPhone string
		Balance     string
		Rows        []struct {
			StudentName    string
			PaymentDate    string
			Description    string
			Amount         string
			TransactionRef string
			Provider       string
		}
		GeneratedAt string
	}{
		ParentPhone: parentPhone,
		Balance:     fmt.Sprintf("%.2f", totalBalance),
		GeneratedAt: time.Now().Format("02 Jan 2006 15:04"),
	}

	for _, r := range rows {
		data.Rows = append(data.Rows, struct {
			StudentName    string
			PaymentDate    string
			Description    string
			Amount         string
			TransactionRef string
			Provider       string
		}{
			r.StudentName,
			r.PaymentDate.Format("02 Jan 2006"),
			r.Description,
			fmt.Sprintf("%.2f", r.Amount),
			r.TransactionRef,
			r.Provider,
		})
	}

	t, err := template.New("parent_history").Parse(tmpl)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
