package validator

import (
	"github.com/solanoize/gotask/internal/dto"
)

func ValidateProfileCreateDTO(dto dto.ProfileCreateDTO) (bool, map[string][]string) {
	var messages map[string][]string = make(map[string][]string)

	if dto.FirstName == "" {
		messages["firstName"] = append(messages["firstName"], "First name tidak boleh kosong.")
	}

	if dto.LastName == "" {
		messages["lastName"] = append(messages["lastName"], "Last name tidak boleh kosong.")
	}

	return len(messages) <= 0, messages
}
