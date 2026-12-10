package auth

import "strings"

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req loginRequest) validate() map[string]string {
	errs := make(map[string]string)

	if strings.TrimSpace(req.Email) == "" {
		errs["email"] = "email is required"
	}

	if req.Password == "" {
		errs["password"] = "password is required"
	}

	return errs
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (req changePasswordRequest) validate() map[string]string {
	errs := make(map[string]string)

	if req.CurrentPassword == "" {
		errs["current_password"] = "current password is required"
	}

	if req.NewPassword == "" {
		errs["new_password"] = "new password is required"
	}

	return errs
}
