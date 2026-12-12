package main

import (
	"github.com/doug-martin/goqu/v9"
)

func findAll(db *goqu.Database) ([]transaction, error) {
	result := make([]transaction, 0)

	err := db.
		From(tableName).
		Select(
			idCol,
			dateCol,
			timeCol,
			qtyCol,
			storeIDCol,
			storeLocCol,
			productIDCol,
			priceCol,
			categoryCol,
			typeCol,
			detailCol,
		).
		Order(goqu.I(idCol).Asc()).
		ScanStructs(&result)

	if err != nil {
		return nil, err
	}

	return result, nil
}
