package binary

const (
	tableName    = "transactions"
	idCol        = "transaction_id"
	dateCol      = "transaction_date"
	timeCol      = "transaction_time"
	qtyCol       = "transaction_qty"
	storeIDCol   = "store_id"
	storeLocCol  = "store_location"
	productIDCol = "product_id"
	priceCol     = "unit_price"
	categoryCol  = "product_category"
	typeCol      = "product_type"
	detailCol    = "product_detail"
)

type transaction struct {
	ID        uint64  `db:"transaction_id" json:"transaction_id"`
	Date      string  `db:"transaction_date" json:"transaction_date"`
	Time      string  `db:"transaction_time" json:"transaction_time"`
	Quantity  uint16  `db:"transaction_qty" json:"transaction_qty"`
	StoreID   uint16  `db:"store_id" json:"store_id"`
	StoreLoc  string  `db:"store_location" json:"store_location"`
	ProductID uint16  `db:"product_id" json:"product_id"`
	Price     float32 `db:"unit_price" json:"unit_price"`
	Category  string  `db:"product_category" json:"product_category"`
	Type      string  `db:"product_type" json:"product_type"`
	Detail    string  `db:"product_detail" json:"product_detail"`
}

type response struct {
	Data        transaction `json:"data"`
	Total       float64     `json:"total"`
	RunningTime float64     `json:"running_time"`
}
