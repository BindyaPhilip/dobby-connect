package registry

type RenewLicenseRequest struct {
	LicenseID string `json:"license_id" validate:"required"`
}
