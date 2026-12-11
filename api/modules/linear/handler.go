package linear

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gitlab.com/Norvet/nvterr"
	"gitlab.com/Norvet/nvtlog"
)

type handler struct {
	service *service
}

func newHandler(service *service) *handler {
	return &handler{service: service}
}

func (h *handler) search(ctx fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params(idCol), 10, 64)

	if err != nil{
		nerr := nvterr.ErrBadRequest
		return nvtlog.ErrorResponse(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	response, err := h.service.search(id)

	if err != nil{
		nerr := nvterr.From(err)
		return nvtlog.ErrorResponse(ctx, nerr, fiber.Map{
			"success": false,
			"message": nerr.Message(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": response,
	})
}
