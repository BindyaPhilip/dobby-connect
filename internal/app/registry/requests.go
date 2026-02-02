package registry

type RenewCertificateRequest struct {
	CertificateID string `json:"licenseId" validate:"required"`
}
