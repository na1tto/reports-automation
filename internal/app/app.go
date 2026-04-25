package app

import (
	"html/template"

	"report-automation/internal/format"
	"report-automation/internal/report"
	"report-automation/internal/transaction"
)

type Config struct {
	ReportOutputDir             string
	ReportProcessingDelayMillis int
	TemplatePath                string
}

// App groups dependencies shared by the HTTP handlers.
type App struct {
	transactions  transaction.Repository
	reportService report.Service
	templates     *template.Template
	config        Config
}

func New() *App {
	config := Config{
		ReportOutputDir:             "reports",
		ReportProcessingDelayMillis: 2_000,
		TemplatePath:                "web/templates/index.html",
	}

	return &App{
		transactions:  transaction.NewMemoryRepository(transaction.SampleData()),
		reportService: report.NewCSVService(config.ReportOutputDir, config.ReportProcessingDelayMillis),
		templates: template.Must(template.New("index.html").Funcs(template.FuncMap{
			"brl": format.BRL,
		}).ParseFiles(config.TemplatePath)),
		config: config,
	}
}
