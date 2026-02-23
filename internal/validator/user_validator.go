package validator

import (
	"net/mail"

	"github.com/solanoize/gotask/internal/dto"
)

func ValidateUserRegistration(dto dto.UserRegistrationDTO) (bool, map[string][]string) {
	var messages map[string][]string = make(map[string][]string)

	if dto.Name == "" {
		messages["name"] = append(messages["name"], "Nilai name tidak boleh kosong")
	}

	if len(dto.Name) == 0 {
		messages["name"] = append(messages["name"], "Nama harus memiliki panjang minimal 5 karakter")
	}

	if dto.Email == "" {
		messages["email"] = append(messages["email"], "Nilai email tidak boleh kosong")
	}

	if _, err := mail.ParseAddress(dto.Email); err != nil {
		messages["email"] = append(messages["email"], "Format email tidak benar")
	}

	if dto.Password == "" {
		messages["password"] = append(messages["password"], "Password tidak boleh kosong")
	}

	if dto.RepeatPassword == "" {
		messages["repeatPassword"] = append(messages["repeatPassword"], "Repeat password tidak boleh kosong")
	}

	if dto.RepeatPassword != dto.Password {
		messages["repeatPassword"] = append(messages["repeatPassword"], "Password tidak sama dengan repeat password")
	}

	return len(messages) <= 0, messages
}

func ValidateUserLoginDTO(dto dto.UserLoginDTO) (bool, map[string][]string) {
	var messages map[string][]string = make(map[string][]string)

	if dto.Email == "" {
		messages["email"] = append(messages["email"], "Nilai email tidak boleh kosong")
	}

	if _, err := mail.ParseAddress(dto.Email); err != nil {
		messages["email"] = append(messages["email"], "Format email tidak benar")
	}

	if dto.Password == "" {
		messages["password"] = append(messages["password"], "Password tidak boleh kosong")
	}

	return len(messages) <= 0, messages
}
