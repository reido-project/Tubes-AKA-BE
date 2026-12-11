package linear

import "github.com/doug-martin/goqu/v9"

type repository struct {
	db *goqu.Database
}

func newRepository(db *goqu.Database) *repository {
	return &repository{db: db}
}

func (r *repository) findAll() ([]transaction, error) {
	result := make([]transaction, 0)

	err := r.db.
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
