package app

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"report-automation/internal/format"
	"report-automation/internal/report"
	"report-automation/internal/transaction"
)

type HomeViewData struct {
	Transactions []transaction.Transaction
	TotalBRL     string
}

func (app *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	items := app.transactions.All()
	data := HomeViewData{
		Transactions: items,
		TotalBRL:     format.BRL(transaction.Sum(items)),
	}

	if err := app.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "error rendering page", http.StatusInternalServerError)
		log.Println("template execute:", err)
	}
}

func (app *App) CreateReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resultCh := make(chan report.Result, 1)
	items := app.transactions.All()

	// The goroutine isolates the generation job. The channel returns the result to
	// the handler without coupling HTTP flow to file-writing details.
	go func() {
		resultCh <- app.reportService.GenerateCSV(items)
	}()

	result := <-resultCh
	if result.Err != nil {
		http.Error(w, "error generating report", http.StatusInternalServerError)
		log.Println("report generation:", result.Err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
<div class="rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-900">
  <div class="flex items-center justify-between gap-4">
    <div>
      <p class="font-semibold">Report generated successfully</p>
      <p class="mt-1 text-emerald-700">CSV file ready for audit and reconciliation.</p>
    </div>
    <a class="inline-flex items-center rounded-md bg-emerald-700 px-4 py-2 font-semibold text-white shadow-sm transition hover:bg-emerald-800" href="/downloads/%s" download>
      Download CSV
    </a>
  </div>
</div>`, template.HTMLEscapeString(result.Filename))
}
