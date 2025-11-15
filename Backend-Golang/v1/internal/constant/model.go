package constant

import "time"

type Inventories struct {
	InventoryCode string `json:"inventory_code" db:"inventory_code"`
	CreatedAt     string `json:"created_at" db:"created_at"`
}

type Queue struct {
	QueueNumber string    `json:"queue_number"`
	CreatedAt   time.Time `json:"created_at"`
}
