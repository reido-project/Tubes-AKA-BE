package modules

import (
	"api/modules/binary"
	"api/modules/linear"
	"github.com/doug-martin/goqu/v9"
	"github.com/gofiber/fiber/v3"
)

func Register(app *fiber.App, db *goqu.Database) {
	binary.Register(app, db)
	linear.Register(app, db)
}


