package handler

import (
	"github.com/gofiber/fiber/v2"

	"bengkel-api/internal/usecase"
	"bengkel-api/pkg/response"
)

// DashboardHandler handles dashboard HTTP endpoints.
type DashboardHandler struct {
	usecase *usecase.DashboardUsecase
}

func NewDashboardHandler(uc *usecase.DashboardUsecase) *DashboardHandler {
	return &DashboardHandler{usecase: uc}
}

// GetStats godoc
// @Summary      Get dashboard statistics
// @Description  Returns real-time statistics for the frontend dashboard (Next.js)
// @Tags         dashboard
// @Produce      json
// @Success      200 {object} response.SuccessResponse{data=usecase.DashboardStats}
// @Router       /api/v1/dashboard/stats [get]
func (h *DashboardHandler) GetStats(c *fiber.Ctx) error {
	stats, err := h.usecase.GetStats(c.UserContext())
	if err != nil {
		return response.JSONError(c, err)
	}

	return response.JSON(c, fiber.StatusOK, stats)
}
