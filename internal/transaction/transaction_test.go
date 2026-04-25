package transaction

import "testing"

func TestMemoryRepositoryReturnsCopy(t *testing.T) {
	repo := NewMemoryRepository([]Transaction{
		{ID: "pay_1", Amount: 1000, Status: "Accepted"},
	})

	items := repo.All()
	items[0].Status = "Changed"

	got := repo.All()[0].Status
	if got != "Accepted" {
		t.Fatalf("repository leaked internal slice, got status %q", got)
	}
}

func TestSum(t *testing.T) {
	items := []Transaction{
		{Amount: 1000},
		{Amount: 2500},
		{Amount: 500},
	}

	if got := Sum(items); got != 4000 {
		t.Fatalf("Sum() = %d, want 4000", got)
	}
}
