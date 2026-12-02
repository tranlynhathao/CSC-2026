package payslip

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"

	wkhtmltopdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

const DefaultTemplate = `<!doctype html>
<html><head><meta charset="utf-8"><style>
body { font-family: sans-serif; color: #243044; padding: 32px; }
header { border-bottom: 2px solid #223b60; margin-bottom: 30px; }
h1 { font-size: 24px; margin-bottom: 4px; }
small { color: #667386; }
table { width: 100%; border-collapse: collapse; margin-top: 28px; }
th, td { padding: 12px; border-bottom: 1px solid #dce2ea; text-align: left; }
.amount { text-align: right; }
.total { font-weight: bold; background: #eef3f8; }
</style></head><body>
<header><small>Payroll Department</small><h1>{{.Document.Title}}</h1></header>
<p><strong>Employee:</strong> {{.Employee.Name}}<br>
<strong>Pay period:</strong> {{.Payslip.Period}}</p>
<table><tr><th>Description</th><th class="amount">Amount</th></tr>
<tr><td>Gross pay</td><td class="amount">{{.Payslip.GrossPay}}</td></tr>
<tr><td>Deductions</td><td class="amount">{{.Payslip.Deductions}}</td></tr>
<tr class="total"><td>Net pay</td><td class="amount">{{.Payslip.NetPay}}</td></tr></table>
</body></html>`

type Input struct {
	Title           string
	Session         Session
	Employee        Employee
	PeriodStart     time.Time
	GrossCents      int64
	DeductionsCents int64
}

type Employee struct {
	Name  string
	Email string
	Role  string
}

type Session struct {
	SID  string
	User Employee
}

type Payslip struct {
	Period     string
	GrossPay   string
	Deductions string
	NetPay     string
}

type Renderer struct {
	PDF *wkhtmltopdf.PDFGenerator
}

type Document struct {
	Title    string
	Renderer *Renderer
}

type PreviewJob struct {
	Session  *Session
	Employee Employee
	Payslip  Payslip
	Document *Document
}

func Render(source string, input Input) ([]byte, error) {
	pdf, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		return nil, err
	}
	pdf.PageSize.Set(wkhtmltopdf.PageSizeA4)
	pdf.Dpi.Set(96)
	title := input.Title
	if title == "" {
		title = "Monthly Payslip"
	}
	job := &PreviewJob{
		Session:  &input.Session,
		Employee: input.Employee,
		Payslip: Payslip{
			Period:     input.PeriodStart.Format("January 2006"),
			GrossPay:   formatCents(input.GrossCents),
			Deductions: formatCents(input.DeductionsCents),
			NetPay:     formatCents(input.GrossCents - input.DeductionsCents),
		},
		Document: &Document{Title: title, Renderer: &Renderer{PDF: pdf}},
	}
	tmpl, err := template.New("payslip").Parse(source)
	if err != nil {
		return nil, fmt.Errorf("template parse: %w", err)
	}
	var html bytes.Buffer
	if err := tmpl.Execute(&html, job); err != nil {
		return nil, fmt.Errorf("template execute: %w", err)
	}
	page := wkhtmltopdf.NewPageReader(strings.NewReader(html.String()))
	page.DisableJavascript.Set(true)
	page.DisableLocalFileAccess.Set(true)
	pdf.AddPage(page)
	if err := pdf.Create(); err != nil {
		return nil, fmt.Errorf("PDF conversion: %w", err)
	}
	return append([]byte(nil), pdf.Bytes()...), nil
}

func formatCents(cents int64) string {
	amount := uint64(cents)
	prefix := "$"
	if cents < 0 {
		amount = uint64(-(cents + 1)) + 1
		prefix = "-$"
	}
	whole := strconv.FormatUint(amount/100, 10)
	for at := len(whole) - 3; at > 0; at -= 3 {
		whole = whole[:at] + "," + whole[at:]
	}
	return fmt.Sprintf("%s%s.%02d", prefix, whole, amount%100)
}
