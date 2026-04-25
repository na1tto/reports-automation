package report

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"report-automation/internal/format"
	"report-automation/internal/transaction"
)

type Service interface {
	GenerateCSV(items []transaction.Transaction) Result
}

type Result struct {
	Filename string
	Err      error
}

type CSVService struct {
	outputDir       string
	processingDelay time.Duration
}

func NewCSVService(outputDir string, processingDelayMillis int) *CSVService {
	return &CSVService{
		outputDir:       outputDir,
		processingDelay: time.Duration(processingDelayMillis) * time.Millisecond,
	}
}

func (service *CSVService) GenerateCSV(items []transaction.Transaction) Result {
	if err := os.MkdirAll(service.outputDir, 0755); err != nil {
		return Result{Err: err}
	}

	// Simulates heavy regulatory automation: queries, validations, and consolidations.
	time.Sleep(service.processingDelay)

	filename := fmt.Sprintf("regulatory-report-%d.csv", time.Now().UnixNano())
	path := filepath.Join(service.outputDir, filename)

	file, err := os.Create(path)
	if err != nil {
		return Result{Err: err}
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"id", "amount_brl", "date", "status"}); err != nil {
		return Result{Err: err}
	}

	for _, item := range items {
		row := []string{
			item.ID,
			format.BRL(item.Amount),
			item.Date.Format("2006-01-02 15:04:05"),
			item.Status,
		}

		if err := writer.Write(row); err != nil {
			return Result{Err: err}
		}
	}

	if err := writer.Error(); err != nil {
		return Result{Err: err}
	}

	return Result{Filename: filename}
}
