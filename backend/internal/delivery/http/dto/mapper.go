package dto

import (
	"fmt"
	"time"

	"bengkel-api/internal/domain/entity"
	"bengkel-api/internal/domain/valueobject"
)

// === ENTITY → RESPONSE MAPPERS ===

func ToDealerResponse(d *entity.Dealer) DealerResponse {
	return DealerResponse{
		ID:        d.ID,
		Name:      d.Name,
		Address:   d.Address,
		Phone:     d.Phone,
		Email:     d.Email,
		IsActive:  d.IsActive,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func ToDealerListResponse(dealers []entity.Dealer) []DealerResponse {
	result := make([]DealerResponse, 0, len(dealers))
	for i := range dealers {
		result = append(result, ToDealerResponse(&dealers[i]))
	}
	return result
}

func ToMechanicResponse(m *entity.Mechanic) MechanicResponse {
	resp := MechanicResponse{
		ID:             m.ID,
		DealerID:       m.DealerID,
		Name:           m.Name,
		Phone:          m.Phone,
		Specialization: m.Specialization,
		IsActive:       m.IsActive,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
	if m.Dealer != nil {
		resp.DealerName = m.Dealer.Name
	}
	return resp
}

func ToMechanicListResponse(mechanics []entity.Mechanic) []MechanicResponse {
	result := make([]MechanicResponse, 0, len(mechanics))
	for i := range mechanics {
		result = append(result, ToMechanicResponse(&mechanics[i]))
	}
	return result
}

func ToVehicleResponse(v *entity.Vehicle) VehicleResponse {
	return VehicleResponse{
		ID:           v.ID,
		DealerID:     v.DealerID,
		PlateNumber:  v.PlateNumber,
		Brand:        v.Brand,
		Model:        v.Model,
		Year:         v.Year,
		Color:        v.Color,
		VIN:          v.VIN,
		LastOdometer: v.LastOdometer,
		HealthStatus: string(v.HealthStatus),
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}

func ToVehicleListResponse(vehicles []entity.Vehicle) []VehicleResponse {
	result := make([]VehicleResponse, 0, len(vehicles))
	for i := range vehicles {
		result = append(result, ToVehicleResponse(&vehicles[i]))
	}
	return result
}

func ToServiceRecordResponse(sr *entity.ServiceRecord) ServiceRecordResponse {
	resp := ServiceRecordResponse{
		ID:          sr.ID,
		VehicleID:   sr.VehicleID,
		MechanicID:  sr.MechanicID,
		DealerID:    sr.DealerID,
		Odometer:    sr.Odometer,
		ServiceType: string(sr.ServiceType),
		Description: sr.Description,
		PartsUsed:   sr.PartsUsed,
		Cost:        sr.Cost,
		Status:      string(sr.Status),
		ServiceDate: sr.ServiceDate,
		CompletedAt: sr.CompletedAt,
		Notes:       sr.Notes,
		CreatedAt:   sr.CreatedAt,
		UpdatedAt:   sr.UpdatedAt,
	}
	if sr.Vehicle != nil {
		resp.VehicleInfo = fmt.Sprintf("%s %s (%s)", sr.Vehicle.Brand, sr.Vehicle.Model, sr.Vehicle.PlateNumber)
	}
	if sr.Mechanic != nil {
		resp.MechanicName = sr.Mechanic.Name
	}
	if sr.Dealer != nil {
		resp.DealerName = sr.Dealer.Name
	}
	return resp
}

func ToServiceRecordListResponse(records []entity.ServiceRecord) []ServiceRecordResponse {
	result := make([]ServiceRecordResponse, 0, len(records))
	for i := range records {
		result = append(result, ToServiceRecordResponse(&records[i]))
	}
	return result
}

// === REQUEST → ENTITY MAPPERS ===

func (r CreateDealerRequest) ToEntity() *entity.Dealer {
	return &entity.Dealer{
		Name:    r.Name,
		Address: r.Address,
		Phone:   r.Phone,
		Email:   r.Email,
	}
}

func (r CreateMechanicRequest) ToEntity() *entity.Mechanic {
	return &entity.Mechanic{
		DealerID:       r.DealerID,
		Name:           r.Name,
		Phone:          r.Phone,
		Specialization: r.Specialization,
	}
}

func (r CreateVehicleRequest) ToEntity() *entity.Vehicle {
	return &entity.Vehicle{
		DealerID:    r.DealerID,
		PlateNumber: r.PlateNumber,
		Brand:       r.Brand,
		Model:       r.Model,
		Year:        r.Year,
		Color:       r.Color,
		VIN:         r.VIN,
	}
}

func (r CreateServiceRecordRequest) ToEntity() (*entity.ServiceRecord, error) {
	serviceDate, err := time.Parse("2006-01-02", r.ServiceDate)
	if err != nil {
		return nil, fmt.Errorf("invalid service_date format, expected YYYY-MM-DD: %w", err)
	}
	return &entity.ServiceRecord{
		VehicleID:   r.VehicleID,
		MechanicID:  r.MechanicID,
		DealerID:    r.DealerID,
		Odometer:    r.Odometer,
		ServiceType: valueobject.ServiceType(r.ServiceType),
		Description: r.Description,
		PartsUsed:   r.PartsUsed,
		Cost:        r.Cost,
		Status:      valueobject.ServiceStatusPending,
		ServiceDate: serviceDate,
		Notes:       r.Notes,
	}, nil
}
