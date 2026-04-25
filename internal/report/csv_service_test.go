package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"report-automation/internal/transaction"
)

func TestCSVServiceGenerateCSV(t *testing.T) {
	outputDir := t.TempDir()
	service := NewCSVService(outputDir, 0)

	result := service.GenerateCSV([]transaction.Transaction{
		{ID: "pay_1", Amount: 12345, Status: "Accepted"},
	})

	if result.Err != nil {
		t.Fatalf("GenerateCSV() returned error: %v", result.Err)
	}

	content, err := os.ReadFile(filepath.Join(outputDir, result.Filename))
	if err != nil {
		t.Fatalf("could not read generated report: %v", err)
	}

	got := string(content)
	if !strings.Contains(got, "id,amount_brl,date,status") {
		t.Fatalf("generated CSV missing header: %q", got)
	}

	if !strings.Contains(got, "pay_1,\"R$ 123,45\"") {
		t.Fatalf("generated CSV missing transaction row: %q", got)
	}
}
