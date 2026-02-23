package handler

import (
	"encoding/json"
	"net/http"

	"github.com/solanoize/gotask/internal/dto"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/mapper"
	"github.com/solanoize/gotask/internal/service"
	"github.com/solanoize/gotask/internal/validator"
)

type IProfileHandler interface {
	Create(w http.ResponseWriter, r *http.Request)
	Me(w http.ResponseWriter, r *http.Request)
}

type profileHandler struct {
	Service service.IProfileService
}

func (p *profileHandler) Create(w http.ResponseWriter, r *http.Request) {
	var err error
	var isValid bool
	var validationMessage map[string][]string
	var writeDTO dto.ProfileCreateDTO = dto.ProfileCreateDTO{}

	// Mapping request body to DTO
	err = json.NewDecoder(r.Body).Decode(&writeDTO)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Invalid JSON payload."})
		return
	}

	// DTO validation
	isValid, validationMessage = validator.ValidateProfileCreateDTO(writeDTO)
	if !isValid {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(validationMessage)
		return
	}

	// Mapping DTO to Entity
	var profile entity.Profile = mapper.ProfileCreateDTOToEntity(writeDTO, r.Context().Value("userID").(uint))

	// Create data
	profile, err = p.Service.Create(profile)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	// Mapping entity to repsonse DTO
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(mapper.EntityToProfileResponseDTO(&profile))

}

func (p *profileHandler) Me(w http.ResponseWriter, r *http.Request) {
	var err error
	var profile entity.Profile = entity.Profile{}

	profile, err = p.Service.Me(r.Context().Value("userID").(uint))

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(mapper.EntityToProfileResponseDTO(&profile))
}

func NewProfileHandler(service service.IProfileService) IProfileHandler {
	return &profileHandler{Service: service}
}
