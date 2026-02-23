package repository

import (
	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/entity"
	"gorm.io/gorm"
)

type IProfileRepository interface {
	Create(profile entity.Profile) (entity.Profile, error)
	Me(userID uint) (entity.Profile, error)
}

type profileRepository struct {
	DB *gorm.DB
}

func (p *profileRepository) Create(profile entity.Profile) (entity.Profile, error) {
	var err error

	err = p.DB.Create(&profile).Error

	return profile, err
}

func (p *profileRepository) Me(userID uint) (entity.Profile, error) {
	var profile entity.Profile
	var err error

	err = p.DB.First(&profile, "user_id = ?", userID).Error
	return profile, err
}

func NewProfileRepository(config config.IAppConfig) IProfileRepository {
	return &profileRepository{DB: config.GetDB()}
}
