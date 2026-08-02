package handlers

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"

	"github.com/ismailahmed/daily-doodle-backend/internal/middleware"
	"github.com/ismailahmed/daily-doodle-backend/internal/service"
)

type DoodleHandler struct {
	svc DoodleServicer
}

func NewDoodleHandler(svc DoodleServicer) *DoodleHandler {
	return &DoodleHandler{svc: svc}
}

type doodleResponse struct {
	ID        string          `json:"id"`
	Date      string          `json:"date"`
	Data      json.RawMessage `json:"data"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

func toDoodleResponse(d service.DoodleDTO) doodleResponse {
	return doodleResponse{
		ID:        d.ID.String(),
		Date:      d.Date,
		Data:      d.Data,
		CreatedAt: d.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: d.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (h *DoodleHandler) List(c *fiber.Ctx) error {
	start := c.Query("start")
	end := c.Query("end")
	if start == "" || end == "" {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_date_range", "Both start and end query params are required (YYYY-MM-DD).")
	}

	doodles, err := h.svc.ListInRange(c.Context(), middleware.UserID(c), start, end)
	if err != nil {
		return err
	}

	responses := make([]doodleResponse, 0, len(doodles))
	for _, d := range doodles {
		responses = append(responses, toDoodleResponse(d))
	}
	return c.JSON(fiber.Map{"doodles": responses})
}

func (h *DoodleHandler) Get(c *fiber.Ctx) error {
	doodle, err := h.svc.Get(c.Context(), middleware.UserID(c), c.Params("date"))
	if err != nil {
		return err
	}
	return c.JSON(toDoodleResponse(doodle))
}

func (h *DoodleHandler) GetToday(c *fiber.Ctx) error {
	today, err := h.svc.TodayDate(c.Context(), middleware.UserID(c))
	if err != nil {
		return err
	}
	doodle, err := h.svc.Get(c.Context(), middleware.UserID(c), today)
	if err != nil {
		return err
	}
	return c.JSON(toDoodleResponse(doodle))
}

type upsertDoodleRequest struct {
	Data json.RawMessage `json:"data" validate:"required"`
}

func (h *DoodleHandler) Upsert(c *fiber.Ctx) error {
	var req upsertDoodleRequest
	if err := c.BodyParser(&req); err != nil {
		return middleware.NewAPIError(fiber.StatusBadRequest, "invalid_body", "Request body is not valid JSON.")
	}
	if len(req.Data) == 0 {
		return middleware.NewAPIError(fiber.StatusBadRequest, "validation_error", "data is required.")
	}

	dateParam := c.Params("date")
	userID := middleware.UserID(c)

	if dateParam == "today" {
		today, err := h.svc.TodayDate(c.Context(), userID)
		if err != nil {
			return err
		}
		dateParam = today
	}

	doodle, inserted, err := h.svc.Upsert(c.Context(), userID, dateParam, req.Data)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	if inserted {
		status = fiber.StatusCreated
	}
	return c.Status(status).JSON(toDoodleResponse(doodle))
}

func (h *DoodleHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.Context(), middleware.UserID(c), c.Params("date")); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
