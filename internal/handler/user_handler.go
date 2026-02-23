package handler

import (
	"encoding/json"
	"net/http"

	"github.com/solanoize/gotask/internal/dto"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/service"
	"github.com/solanoize/gotask/internal/validator"
)

type IUserHandler interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
}

type userHadler struct {
	UserService service.IUserService
}

func (u *userHadler) GetService() service.IUserService {
	return u.UserService
}

func (u *userHadler) SetService(service service.IUserService) {
	u.UserService = service
}

func (u *userHadler) Register(w http.ResponseWriter, r *http.Request) {
	var err error
	var userRegistrationDTO dto.UserRegistrationDTO = dto.UserRegistrationDTO{}
	var validationMessage map[string][]string
	var status bool

	json.NewDecoder(r.Body).Decode(&userRegistrationDTO)

	status, validationMessage = validator.ValidateUserRegistration(userRegistrationDTO)
	if !status {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(validationMessage)
		return
	}

	status, err = u.UserService.EnsureEmailNotExists(userRegistrationDTO.Email)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	var user entity.User = entity.User{
		Name:     userRegistrationDTO.Name,
		Email:    userRegistrationDTO.Email,
		Password: userRegistrationDTO.Password,
	}
	user, err = u.UserService.Register(user)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	var userResponseDTO dto.UserResponseDTO = dto.UserResponseDTO{
		Email: user.Email,
		Name:  user.Name,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(userResponseDTO)
}

func (u *userHadler) Login(w http.ResponseWriter, r *http.Request) {
	var userLoginDTO dto.UserLoginDTO = dto.UserLoginDTO{}
	var isValid bool
	var validationMessage map[string][]string = make(map[string][]string)
	var err error
	var token string

	err = json.NewDecoder(r.Body).Decode(&userLoginDTO)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": "Invalid JSON payload."})
		return
	}

	isValid, validationMessage = validator.ValidateUserLoginDTO(userLoginDTO)
	if !isValid {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(validationMessage)
		return
	}

	token, err = u.UserService.Login(userLoginDTO.Email, userLoginDTO.Password)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"detail": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dto.UserTokenDTO{Token: token})
}

func NewUserHandler(userService service.IUserService) IUserHandler {
	return &userHadler{UserService: userService}
}
