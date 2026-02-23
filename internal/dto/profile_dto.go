package dto

type ProfileResponseDTO struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"userId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Address   string `json:"address"`
	Active    bool   `json:"active"`
}

type ProfileCreateDTO struct {
	UserID    uint   `json:"userId"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Address   string `json:"address"`
	Active    bool   `json:"active"`
}
