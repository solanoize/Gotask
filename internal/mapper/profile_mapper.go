package mapper

import (
	"github.com/solanoize/gotask/internal/dto"
	"github.com/solanoize/gotask/internal/entity"
)

func EntityToProfileResponseDTO(profile *entity.Profile) dto.ProfileResponseDTO {
	return dto.ProfileResponseDTO{
		ID:        profile.ID,
		UserID:    profile.UserID,
		FirstName: profile.FirstName,
		LastName:  profile.LastName,
		Address:   profile.Address,
		Active:    profile.Active,
	}
}

func ProfileCreateDTOToEntity(dto dto.ProfileCreateDTO, userID uint) entity.Profile {

	return entity.Profile{
		UserID:    userID,
		FirstName: dto.FirstName,
		LastName:  dto.LastName,
		Address:   dto.Address,
		Active:    dto.Active,
	}
}
