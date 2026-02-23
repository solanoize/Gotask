package repository

import (
	"github.com/solanoize/gotask/internal/entity"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type IUserRepository interface {
	FindByEmail(email string) (entity.User, error)
	Create(user entity.User) (entity.User, error)
	EmailExist(email string) (bool, error)
	CheckID(id uint) (bool, error)
	CheckPassword(password string, user entity.User) (bool, error)
}

type userRepository struct {
	DB *gorm.DB
}

func (u *userRepository) CheckID(id uint) (bool, error) {
	var err error
	var count int64

	err = u.DB.Model(&entity.User{}).Where("id = ?", id).Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (u *userRepository) FindByEmail(email string) (entity.User, error) {
	var user entity.User
	var err error = u.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return entity.User{}, err
	}

	return user, nil
}

func (u *userRepository) Create(user entity.User) (entity.User, error) {
	var err error
	var hashed []byte

	hashed, err = bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, err
	}

	user.Password = string(hashed)
	err = u.DB.Create(&user).Error
	if err != nil {
		return entity.User{}, err
	}

	return user, nil
}

func (u *userRepository) EmailExist(email string) (bool, error) {
	var user entity.User
	var err error

	err = u.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func (u *userRepository) CheckPassword(password string, user entity.User) (bool, error) {
	var err error

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return false, err
	}

	return true, nil
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &userRepository{DB: db}
}
