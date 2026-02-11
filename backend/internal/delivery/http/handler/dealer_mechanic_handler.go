package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"bengkel-api/internal/delivery/http/dto"
	"bengkel-api/internal/usecase"
	"bengkel-api/pkg/apperror"
	"bengkel-api/pkg/response"
	"bengkel-api/pkg/validator"
)

// DealerHandler handles dealer HTTP endpoints.
type DealerHandler struct {
	usecase   *usecase.DealerUsecase
	validator *validator.Validator
}

func NewDealerHandler(uc *usecase.DealerUsecase, v *validator.Validator) *DealerHandler {
	return &DealerHandler{usecase: uc, validator: v}
}

// Create godoc
// @Summary      Create a new dealer
// @Tags         dealers
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateDealerRequest true "Dealer data"
// @Success      201 {object} response.SuccessResponse{data=dto.DealerResponse}
// @Failure      422 {object} response.ErrorResponse
// @Router       /api/v1/dealers [post]
func (h *DealerHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateDealerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	dealer := req.ToEntity()
	if err := h.usecase.Create(c.UserContext(), dealer); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusCreated, "dealer created successfully", dto.ToDealerResponse(dealer))
}

// GetByID godoc
// @Summary      Get dealer by ID
// @Tags         dealers
// @Produce      json
// @Param        id path string true "Dealer UUID"
// @Success      200 {object} response.SuccessResponse{data=dto.DealerResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/dealers/{id} [get]
func (h *DealerHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	dealer, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	return response.JSON(c, fiber.StatusOK, dto.ToDealerResponse(dealer))
}

// List godoc
// @Summary      List dealers
// @Tags         dealers
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        per_page query int false "Items per page" default(10)
// @Param        search query string false "Search by name or address"
// @Success      200 {object} response.SuccessResponse{data=[]dto.DealerResponse}
// @Router       /api/v1/dealers [get]
func (h *DealerHandler) List(c *fiber.Ctx) error {
	params := parseListParams(c)

	dealers, total, err := h.usecase.List(c.UserContext(), params)
	if err != nil {
		return response.JSONError(c, err)
	}

	totalPages := (total + int64(params.Limit()) - 1) / int64(params.Limit())
	return response.JSONWithMeta(c, fiber.StatusOK, dto.ToDealerListResponse(dealers), &response.Meta{
		Page:       params.Page,
		PerPage:    params.Limit(),
		Total:      total,
		TotalPages: totalPages,
	})
}

// Update godoc
// @Summary      Update dealer
// @Tags         dealers
// @Accept       json
// @Produce      json
// @Param        id path string true "Dealer UUID"
// @Param        request body dto.UpdateDealerRequest true "Updated dealer data"
// @Success      200 {object} response.SuccessResponse{data=dto.DealerResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/dealers/{id} [put]
func (h *DealerHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	var req dto.UpdateDealerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	dealer, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	dealer.Name = req.Name
	dealer.Address = req.Address
	dealer.Phone = req.Phone
	dealer.Email = req.Email
	if req.IsActive != nil {
		dealer.IsActive = *req.IsActive
	}

	if err := h.usecase.Update(c.UserContext(), dealer); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "dealer updated successfully", dto.ToDealerResponse(dealer))
}

// Delete godoc
// @Summary      Delete dealer
// @Tags         dealers
// @Produce      json
// @Param        id path string true "Dealer UUID"
// @Success      200 {object} response.SuccessResponse
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/dealers/{id} [delete]
func (h *DealerHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	if err := h.usecase.Delete(c.UserContext(), id); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "dealer deleted successfully", nil)
}

// ===== MECHANIC HANDLER =====

// MechanicHandler handles mechanic HTTP endpoints.
type MechanicHandler struct {
	usecase   *usecase.MechanicUsecase
	validator *validator.Validator
}

func NewMechanicHandler(uc *usecase.MechanicUsecase, v *validator.Validator) *MechanicHandler {
	return &MechanicHandler{usecase: uc, validator: v}
}

// Create godoc
// @Summary      Create a new mechanic
// @Tags         mechanics
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateMechanicRequest true "Mechanic data"
// @Success      201 {object} response.SuccessResponse{data=dto.MechanicResponse}
// @Failure      422 {object} response.ErrorResponse
// @Router       /api/v1/mechanics [post]
func (h *MechanicHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateMechanicRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	mechanic := req.ToEntity()
	if err := h.usecase.Create(c.UserContext(), mechanic); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusCreated, "mechanic created successfully", dto.ToMechanicResponse(mechanic))
}

// GetByID godoc
// @Summary      Get mechanic by ID
// @Tags         mechanics
// @Produce      json
// @Param        id path string true "Mechanic UUID"
// @Success      200 {object} response.SuccessResponse{data=dto.MechanicResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/mechanics/{id} [get]
func (h *MechanicHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	mechanic, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	return response.JSON(c, fiber.StatusOK, dto.ToMechanicResponse(mechanic))
}

// List godoc
// @Summary      List mechanics
// @Tags         mechanics
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        per_page query int false "Items per page" default(10)
// @Param        search query string false "Search by name or specialization"
// @Success      200 {object} response.SuccessResponse{data=[]dto.MechanicResponse}
// @Router       /api/v1/mechanics [get]
func (h *MechanicHandler) List(c *fiber.Ctx) error {
	params := parseListParams(c)

	mechanics, total, err := h.usecase.List(c.UserContext(), params)
	if err != nil {
		return response.JSONError(c, err)
	}

	totalPages := (total + int64(params.Limit()) - 1) / int64(params.Limit())
	return response.JSONWithMeta(c, fiber.StatusOK, dto.ToMechanicListResponse(mechanics), &response.Meta{
		Page:       params.Page,
		PerPage:    params.Limit(),
		Total:      total,
		TotalPages: totalPages,
	})
}

// Update godoc
// @Summary      Update mechanic
// @Tags         mechanics
// @Accept       json
// @Produce      json
// @Param        id path string true "Mechanic UUID"
// @Param        request body dto.UpdateMechanicRequest true "Updated mechanic data"
// @Success      200 {object} response.SuccessResponse{data=dto.MechanicResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/mechanics/{id} [put]
func (h *MechanicHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	var req dto.UpdateMechanicRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	mechanic, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	mechanic.DealerID = req.DealerID
	mechanic.Name = req.Name
	mechanic.Phone = req.Phone
	mechanic.Specialization = req.Specialization
	if req.IsActive != nil {
		mechanic.IsActive = *req.IsActive
	}

	if err := h.usecase.Update(c.UserContext(), mechanic); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "mechanic updated successfully", dto.ToMechanicResponse(mechanic))
}

// Delete godoc
// @Summary      Delete mechanic
// @Tags         mechanics
// @Produce      json
// @Param        id path string true "Mechanic UUID"
// @Success      200 {object} response.SuccessResponse
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/mechanics/{id} [delete]
func (h *MechanicHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	if err := h.usecase.Delete(c.UserContext(), id); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "mechanic deleted successfully", nil)
}
