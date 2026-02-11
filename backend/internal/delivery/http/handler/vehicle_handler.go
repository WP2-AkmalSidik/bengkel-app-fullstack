package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"bengkel-api/internal/delivery/http/dto"
	"bengkel-api/internal/domain/repository"
	"bengkel-api/internal/usecase"
	"bengkel-api/pkg/response"
	"bengkel-api/pkg/validator"
)

// VehicleHandler handles vehicle HTTP endpoints.
type VehicleHandler struct {
	usecase   *usecase.VehicleUsecase
	validator *validator.Validator
}

func NewVehicleHandler(uc *usecase.VehicleUsecase, v *validator.Validator) *VehicleHandler {
	return &VehicleHandler{usecase: uc, validator: v}
}

// Create godoc
// @Summary      Create a new vehicle
// @Description  Register a new vehicle in the system
// @Tags         vehicles
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateVehicleRequest true "Vehicle data"
// @Success      201 {object} response.SuccessResponse{data=dto.VehicleResponse}
// @Failure      400 {object} response.ErrorResponse
// @Failure      409 {object} response.ErrorResponse
// @Failure      422 {object} response.ErrorResponse
// @Router       /api/v1/vehicles [post]
func (h *VehicleHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateVehicleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, err)
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	vehicle := req.ToEntity()
	if err := h.usecase.Create(c.UserContext(), vehicle); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusCreated, "vehicle created successfully", dto.ToVehicleResponse(vehicle))
}

// GetByID godoc
// @Summary      Get vehicle by ID
// @Description  Get a vehicle by its UUID
// @Tags         vehicles
// @Produce      json
// @Param        id path string true "Vehicle UUID"
// @Success      200 {object} response.SuccessResponse{data=dto.VehicleResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/vehicles/{id} [get]
func (h *VehicleHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, err)
	}

	vehicle, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	return response.JSON(c, fiber.StatusOK, dto.ToVehicleResponse(vehicle))
}

// List godoc
// @Summary      List vehicles
// @Description  Get paginated list of vehicles
// @Tags         vehicles
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        per_page query int false "Items per page" default(10)
// @Param        search query string false "Search by plate, brand, or model"
// @Success      200 {object} response.SuccessResponse{data=[]dto.VehicleResponse}
// @Router       /api/v1/vehicles [get]
func (h *VehicleHandler) List(c *fiber.Ctx) error {
	params := parseListParams(c)

	vehicles, total, err := h.usecase.List(c.UserContext(), params)
	if err != nil {
		return response.JSONError(c, err)
	}

	totalPages := (total + int64(params.Limit()) - 1) / int64(params.Limit())
	return response.JSONWithMeta(c, fiber.StatusOK, dto.ToVehicleListResponse(vehicles), &response.Meta{
		Page:       params.Page,
		PerPage:    params.Limit(),
		Total:      total,
		TotalPages: totalPages,
	})
}

// Update godoc
// @Summary      Update vehicle
// @Description  Update an existing vehicle
// @Tags         vehicles
// @Accept       json
// @Produce      json
// @Param        id path string true "Vehicle UUID"
// @Param        request body dto.UpdateVehicleRequest true "Vehicle data"
// @Success      200 {object} response.SuccessResponse{data=dto.VehicleResponse}
// @Failure      404 {object} response.ErrorResponse
// @Failure      422 {object} response.ErrorResponse
// @Router       /api/v1/vehicles/{id} [put]
func (h *VehicleHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, err)
	}

	var req dto.UpdateVehicleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, err)
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	vehicle, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	vehicle.DealerID = req.DealerID
	vehicle.PlateNumber = req.PlateNumber
	vehicle.Brand = req.Brand
	vehicle.Model = req.Model
	vehicle.Year = req.Year
	vehicle.Color = req.Color
	vehicle.VIN = req.VIN

	if err := h.usecase.Update(c.UserContext(), vehicle); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "vehicle updated successfully", dto.ToVehicleResponse(vehicle))
}

// Delete godoc
// @Summary      Delete vehicle
// @Description  Soft delete a vehicle
// @Tags         vehicles
// @Produce      json
// @Param        id path string true "Vehicle UUID"
// @Success      200 {object} response.SuccessResponse
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/vehicles/{id} [delete]
func (h *VehicleHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, err)
	}

	if err := h.usecase.Delete(c.UserContext(), id); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "vehicle deleted successfully", nil)
}

// parseListParams extracts pagination/search params from query string.
func parseListParams(c *fiber.Ctx) repository.ListParams {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))
	search := c.Query("search")

	if page <= 0 {
		page = 1
	}

	return repository.ListParams{
		Page:    page,
		PerPage: perPage,
		Search:  search,
	}
}
