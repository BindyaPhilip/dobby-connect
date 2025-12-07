package certification

import (
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"
)

type CertificationRequest struct {
	TrackingNumber     string               `json:"trackingNumber"`
	CertificationType  db.CertificationType `json:"certificationType"`
	Sections           []string             `json:"sections"`
	ApplicantName      string               `json:"applicantName"`
	ApplicantEmail     string               `json:"applicantEmail"`
	ApplicantPhone     string               `json:"applicantPhone"`
	ApplicantPlace     string               `json:"applicantPlace"`
	RegistrationNumber string               `json:"registrationNumber"`
	RegistrationDate   time.Time            `json:"registrationDate"`
	Purpose            string               `json:"purpose"`
}

type SubmitCertificationRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}
