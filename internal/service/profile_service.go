package service

import (
	"errors"
	"log"

	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/helpers"
	"github.com/solanoize/gotask/internal/repository"
)

type IProfileService interface {
	Create(profile entity.Profile) (entity.Profile, error)
	Me(userID uint) (entity.Profile, error)
}

type profileService struct {
	ProfileRepository repository.IProfileRepository
	UserRepository    repository.IUserRepository
	Logger            *log.Logger
}

func (p *profileService) Create(profile entity.Profile) (entity.Profile, error) {
	var err error
	var userExist bool
	// memeriksa apakah profile UserID ada di user
	userExist, err = p.UserRepository.CheckID(profile.UserID)
	if err != nil {
		helpers.LogError(err, p.Logger)
		return entity.Profile{}, errors.New("Terjadi kesalahan sistem saat memvalidasi User.")
	}

	if !userExist {
		return entity.Profile{}, errors.New("User tidak ditemukan, tidak bisa membuat profile.")
	}

	profile, err = p.ProfileRepository.Me(profile.UserID)
	if err != nil && err.Error() != "record not found" {
		helpers.LogError(err, p.Logger)
		return entity.Profile{}, errors.New("Terjadi kesalahan sistem saat mengecek data profile.")
	}

	if profile.UserID != 0 {
		return entity.Profile{}, errors.New("Profile sudah terdaftar.")
	}

	profile, err = p.ProfileRepository.Create(profile)
	if err != nil {
		helpers.LogError(err, p.Logger)
		return entity.Profile{}, errors.New("Terjadi kesalahan saat membuat data profile. Profile kemungkinan sudah ada di dalam sistem.")
	}

	return profile, nil
}

func (p *profileService) Me(userID uint) (entity.Profile, error) {
	var err error
	var profile entity.Profile

	profile, err = p.ProfileRepository.Me(userID)

	if err != nil {
		helpers.LogError(err, p.Logger)
		return entity.Profile{}, errors.New("Profile tidak ditemukan")
	}

	return profile, nil
}

func NewProfileService(
	profileRepository repository.IProfileRepository,
	userRepository repository.IUserRepository,
	config config.IAppConfig) IProfileService {
	return &profileService{
		ProfileRepository: profileRepository,
		UserRepository:    userRepository,
		Logger:            config.GetLogger(),
	}
}
