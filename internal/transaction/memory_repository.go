package transaction

type MemoryRepository struct {
	items []Transaction
}

func NewMemoryRepository(items []Transaction) *MemoryRepository {
	return &MemoryRepository{items: items}
}

func (repo *MemoryRepository) All() []Transaction {
	items := make([]Transaction, len(repo.items))
	copy(items, repo.items)
	return items
}
