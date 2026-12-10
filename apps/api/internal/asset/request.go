package asset

import "strings"

type createAssetRequest struct {
	Name        string
	Description string
}

func (req createAssetRequest) validate() map[string]string {
	errs := make(map[string]string)

	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "name is required"
	}

	return errs
}

type updateAssetRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (req updateAssetRequest) validate() map[string]string {
	errs := make(map[string]string)

	if strings.TrimSpace(req.Name) == "" {
		errs["name"] = "name is required"
	}

	return errs
}
