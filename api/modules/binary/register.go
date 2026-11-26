package binary

import (
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v3"
)

func Register(app *fiber.App, db *goqu.Database) {
	repo := newRepository(db)
	service := newService(repo)
	handler := newHandler(service)

	binary := app.Group("/binary")

	binary.Post("/:transaction_id", handler.search)
}
