package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"bengkel-api/internal/delivery/http/dto"
	"bengkel-api/internal/domain/valueobject"
	"bengkel-api/internal/usecase"
	"bengkel-api/pkg/apperror"
	"bengkel-api/pkg/response"
	"bengkel-api/pkg/validator"
)

// ServiceRecordHandler handles service record HTTP endpoints.
type ServiceRecordHandler struct {
	usecase   *usecase.ServiceRecordUsecase
	validator *validator.Validator
}

func NewServiceRecordHandler(uc *usecase.ServiceRecordUsecase, v *validator.Validator) *ServiceRecordHandler {
	return &ServiceRecordHandler{usecase: uc, validator: v}
}

// Create godoc
// @Summary      Create a new service record
// @Description  Record a new service event for a vehicle. Validates odometer is >= previous reading.
// @Tags         service-records
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateServiceRecordRequest true "Service record data"
// @Success      201 {object} response.SuccessResponse{data=dto.ServiceRecordResponse}
// @Failure      400 {object} response.ErrorResponse
// @Failure      422 {object} response.ErrorResponse "Odometer validation failure"
// @Router       /api/v1/service-records [post]
func (h *ServiceRecordHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateServiceRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	record, err := req.ToEntity()
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest(err.Error()))
	}

	if err := h.usecase.Create(c.UserContext(), record); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusCreated, "service record created successfully", dto.ToServiceRecordResponse(record))
}

// GetByID godoc
// @Summary      Get service record by ID
// @Description  Get a service record with vehicle, mechanic, and dealer info
// @Tags         service-records
// @Produce      json
// @Param        id path string true "Service Record UUID"
// @Success      200 {object} response.SuccessResponse{data=dto.ServiceRecordResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/service-records/{id} [get]
func (h *ServiceRecordHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	record, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	return response.JSON(c, fiber.StatusOK, dto.ToServiceRecordResponse(record))
}

// List godoc
// @Summary      List service records
// @Description  Get paginated list of service records
// @Tags         service-records
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        per_page query int false "Items per page" default(10)
// @Success      200 {object} response.SuccessResponse{data=[]dto.ServiceRecordResponse}
// @Router       /api/v1/service-records [get]
func (h *ServiceRecordHandler) List(c *fiber.Ctx) error {
	params := parseListParams(c)

	records, total, err := h.usecase.List(c.UserContext(), params)
	if err != nil {
		return response.JSONError(c, err)
	}

	totalPages := (total + int64(params.Limit()) - 1) / int64(params.Limit())
	return response.JSONWithMeta(c, fiber.StatusOK, dto.ToServiceRecordListResponse(records), &response.Meta{
		Page:       params.Page,
		PerPage:    params.Limit(),
		Total:      total,
		TotalPages: totalPages,
	})
}

// ListByVehicle godoc
// @Summary      List service records by vehicle
// @Description  Get service history for a specific vehicle
// @Tags         service-records
// @Produce      json
// @Param        vehicleId path string true "Vehicle UUID"
// @Param        page query int false "Page number" default(1)
// @Param        per_page query int false "Items per page" default(10)
// @Success      200 {object} response.SuccessResponse{data=[]dto.ServiceRecordResponse}
// @Router       /api/v1/vehicles/{vehicleId}/service-records [get]
func (h *ServiceRecordHandler) ListByVehicle(c *fiber.Ctx) error {
	vehicleID, err := uuid.Parse(c.Params("vehicleId"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid vehicle UUID"))
	}

	params := parseListParams(c)

	records, total, err := h.usecase.ListByVehicleID(c.UserContext(), vehicleID, params)
	if err != nil {
		return response.JSONError(c, err)
	}

	totalPages := (total + int64(params.Limit()) - 1) / int64(params.Limit())
	return response.JSONWithMeta(c, fiber.StatusOK, dto.ToServiceRecordListResponse(records), &response.Meta{
		Page:       params.Page,
		PerPage:    params.Limit(),
		Total:      total,
		TotalPages: totalPages,
	})
}

// Update godoc
// @Summary      Update service record
// @Description  Update an existing service record
// @Tags         service-records
// @Accept       json
// @Produce      json
// @Param        id path string true "Service Record UUID"
// @Param        request body dto.UpdateServiceRecordRequest true "Updated data"
// @Success      200 {object} response.SuccessResponse{data=dto.ServiceRecordResponse}
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/service-records/{id} [put]
func (h *ServiceRecordHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	var req dto.UpdateServiceRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid request body"))
	}
	if err := h.validator.Validate(req); err != nil {
		return response.JSONError(c, err)
	}

	record, err := h.usecase.GetByID(c.UserContext(), id)
	if err != nil {
		return response.JSONError(c, err)
	}

	serviceDate, err := time.Parse("2006-01-02", req.ServiceDate)
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid service_date format"))
	}

	record.MechanicID = req.MechanicID
	record.Odometer = req.Odometer
	record.ServiceType = valueobject.ServiceType(req.ServiceType)
	record.Description = req.Description
	record.PartsUsed = req.PartsUsed
	record.Cost = req.Cost
	record.Status = valueobject.ServiceRecordStatus(req.Status)
	record.ServiceDate = serviceDate
	record.Notes = req.Notes

	if err := h.usecase.Update(c.UserContext(), record); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "service record updated successfully", dto.ToServiceRecordResponse(record))
}

// Delete godoc
// @Summary      Delete service record
// @Description  Soft delete a service record
// @Tags         service-records
// @Produce      json
// @Param        id path string true "Service Record UUID"
// @Success      200 {object} response.SuccessResponse
// @Failure      404 {object} response.ErrorResponse
// @Router       /api/v1/service-records/{id} [delete]
func (h *ServiceRecordHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.JSONError(c, apperror.NewBadRequest("invalid UUID"))
	}

	if err := h.usecase.Delete(c.UserContext(), id); err != nil {
		return response.JSONError(c, err)
	}

	return response.JSONWithMessage(c, fiber.StatusOK, "service record deleted successfully", nil)
}
