package user

import "strings"

type registerUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (req registerUserRequest) validate() map[string]string {
	errs := make(map[string]string)

	if strings.TrimSpace(req.Email) == "" {
		errs["email"] = "email is required"
	}

	if req.Password == "" {
		errs["password"] = "password is required"
	}

	if len(req.Password) > 1024 {
		errs["password"] = "password is too long"
	}

	return errs
}
