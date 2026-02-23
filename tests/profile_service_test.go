package tests

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/repository"
	"github.com/solanoize/gotask/internal/service"
	"gorm.io/gorm"
)

func TestProfileServiceCreate(t *testing.T) {
	var err error
	var mock sqlmock.Sqlmock
	var db *gorm.DB

	db, mock = GetConnection()
	var appConfig config.IAppConfig = config.NewAppConfig()
	appConfig.SetDB(db)
	appConfig.SetLogger(config.GetLogger())

	var profileRepository repository.IProfileRepository = repository.NewProfileRepository(appConfig)
	var userRepository repository.IUserRepository = repository.NewUserRepository(appConfig)
	var userService service.IUserService = service.NewUserService(userRepository, appConfig)
	var profileService service.IProfileService = service.NewProfileService(profileRepository, userRepository, appConfig)

	mock.ExpectQuery(`INSERT INTO "users"`).
		WithArgs(
			sqlmock.AnyArg(),  // created_at
			sqlmock.AnyArg(),  // updated_at
			sqlmock.AnyArg(),  // deleted_at
			"Andika",          // name
			"andika@mail.com", // email
			sqlmock.AnyArg(),  // password (karena udah di-hash)
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1)) // GORM butuh ID balikan
	var user = entity.User{
		Name:     "Andika",
		Email:    "andika@mail.com",
		Password: "12345",
	}

	user, err = userService.Register(user)

	if err != nil {
		t.Error(err.Error())
	}

	mock.ExpectQuery(`SELECT \* FROM "profiles" WHERE user_id = \$1`).
		WithArgs(user.ID, 1). // Argumen $1 = user.ID, Argumen $2 = 1 (Limit)
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}))

	mock.ExpectQuery(`INSERT INTO "profiles"`).
		WithArgs(
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at
			user.ID,          // user_id
			"Andika",         // first_name
			"Saleh",          // last_name
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1)) // Return ID 1 untuk profile
	var profile = entity.Profile{
		UserID:    user.ID,
		FirstName: "Andika",
		LastName:  "Saleh",
	}

	profile, err = profileService.Create(profile)

	if err != nil {
		t.Error(err.Error())
	}
}
