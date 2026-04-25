package transaction

import "time"

func SampleData() []Transaction {
	return []Transaction{
		{ID: "pay_1001", Amount: 25990, Date: time.Date(2026, 4, 21, 10, 12, 0, 0, time.Local), Status: "Accepted"},
		{ID: "pay_1002", Amount: 7990, Date: time.Date(2026, 4, 21, 11, 4, 0, 0, time.Local), Status: "Pending"},
		{ID: "pay_1003", Amount: 145000, Date: time.Date(2026, 4, 22, 9, 44, 0, 0, time.Local), Status: "Accepted"},
		{ID: "pay_1004", Amount: 42990, Date: time.Date(2026, 4, 22, 16, 18, 0, 0, time.Local), Status: "In Revision"},
		{ID: "pay_1005", Amount: 18990, Date: time.Date(2026, 4, 23, 14, 33, 0, 0, time.Local), Status: "Accepted"},
		{ID: "pay_1006", Amount: 9990, Date: time.Date(2026, 4, 23, 18, 51, 0, 0, time.Local), Status: "Declined"},
		{ID: "pay_1007", Amount: 5400, Date: time.Date(2026, 4, 24, 8, 47, 0, 0, time.Local), Status: "Accepted"},
	}
}
