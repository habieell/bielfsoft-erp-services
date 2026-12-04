package payloads

// CreateUserForm ...
type CreateUserForm struct {
	Email         string  `json:"email" binding:"required,email,max=255"`
	Role          *string `json:"role" binding:"omitempty,oneof=ADMIN HR FINANCE EMPLOYEE"`
	Password      *string `json:"password" binding:"omitempty,min=6"`
	NIP           string  `json:"nip" binding:"required,max=100"`
	FirstName     string  `json:"first_name" binding:"required,max=100"`
	LastName      *string `json:"last_name" binding:"omitempty,max=100"`
	Nickname      *string `json:"nickname" binding:"omitempty,max=100"`
	Gender        *string `json:"gender" binding:"omitempty,oneof=M F"`
	BirthPlace    *string `json:"birth_place" binding:"omitempty,max=100"`
	BirthDate     *string `json:"birth_date" binding:"omitempty"`
	BloodType     *string `json:"blood_type" binding:"omitempty,oneof=A B AB O UNKNOWN"`
	Height        *int    `json:"height" binding:"omitempty"`
	Weight        *int    `json:"weight" binding:"omitempty"`
	PhotoURL      *string `json:"photo_url" binding:"omitempty"`
	MaritalStatus *string `json:"marital_status" binding:"omitempty,oneof=SINGLE MARRIED"`
}

// UpdateUserForm ...
type UpdateUserForm struct {
	Email         *string `json:"email" binding:"omitempty,email,max=255"`
	Role          *string `json:"role" binding:"omitempty,oneof=ADMIN HR FINANCE EMPLOYEE"`
	Password      *string `json:"password" binding:"omitempty,min=6"`
	NIP           *string `json:"nip" binding:"omitempty,max=100"`
	FirstName     *string `json:"first_name" binding:"omitempty,max=100"`
	LastName      *string `json:"last_name" binding:"omitempty,max=100"`
	Nickname      *string `json:"nickname" binding:"omitempty,max=100"`
	Gender        *string `json:"gender" binding:"omitempty,oneof=M F"`
	BirthPlace    *string `json:"birth_place" binding:"omitempty,max=100"`
	BirthDate     *string `json:"birth_date" binding:"omitempty"`
	BloodType     *string `json:"blood_type" binding:"omitempty,oneof=A B AB O UNKNOWN"`
	Height        *int    `json:"height" binding:"omitempty"`
	Weight        *int    `json:"weight" binding:"omitempty"`
	PhotoURL      *string `json:"photo_url" binding:"omitempty"`
	MaritalStatus *string `json:"marital_status" binding:"omitempty,oneof=SINGLE MARRIED"`
}
