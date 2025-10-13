package registry

type RenewLicenseRequest struct {
	LicenseID string `json:"licenseId" validate:"required"`
}
