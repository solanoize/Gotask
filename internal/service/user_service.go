package service

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/helpers"
	"github.com/solanoize/gotask/internal/repository"
)

type IUserService interface {
	EnsureEmailNotExists(email string) (bool, error)
	Register(user entity.User) (entity.User, error)
	Login(email string, password string) (string, error)
}

type userService struct {
	UserRepository repository.IUserRepository
	Logger         *log.Logger
}

func (u *userService) EnsureEmailNotExists(email string) (bool, error) {
	var err error
	var emailExist bool

	emailExist, err = u.UserRepository.EmailExist(email)

	if err != nil {
		helpers.LogError(err, u.Logger)
		return false, errors.New("Terjadi kesalahan")
	}

	if !emailExist {
		return false, errors.New("Email sudah terdaftar")
	}

	return true, nil
}

func (u *userService) Register(user entity.User) (entity.User, error) {
	var err error
	user, err = u.UserRepository.Create(user)

	if err != nil {
		helpers.LogError(err, u.Logger)
		return entity.User{}, errors.New("Registrasi gagal, silahkan coba kembali.")
	}

	return user, nil
}

func (u *userService) Login(email string, password string) (string, error) {
	var err error
	var user entity.User
	var token string
	var status bool

	user, err = u.UserRepository.FindByEmail(email)
	if err != nil {
		helpers.LogError(err, u.Logger)
		return "", errors.New("Email belum terdaftar.")
	}

	status, err = u.UserRepository.CheckPassword(password, user)
	if err != nil {
		helpers.LogError(err, u.Logger)
		return "", errors.New("email atau password salah.")
	}

	if !status {
		return "", errors.New("Password tidak cocok.")
	}

	token, err = u.GenerateJWT(user.ID)
	if err != nil {
		helpers.LogError(err, u.Logger)
		return "", errors.New("Login gagal, terjadi kesalagan saat menghasilkan token.")
	}

	return token, nil
}

func (service *userService) GenerateJWT(userID uint) (string, error) {
	var jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	var claims jwt.Claims = jwt.MapClaims{
		"userId": userID,
		"exp":    time.Now().Add(time.Hour * 90).Unix(),
	}

	var token *jwt.Token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func NewUserService(logger *log.Logger, userRepository repository.IUserRepository) IUserService {
	return &userService{
		UserRepository: userRepository,
		Logger:         logger,
	}
}
