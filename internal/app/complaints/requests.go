package complaints

import (
	"fmt"
	"strings"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type CreateComplaintRequest struct {
	TrackingNumber             string `json:"trackingNumber"`
	ComplaintTypeID            string `json:"complaintTypeId"`
	OrganizationID             string `json:"organizationId"`
	IsCustomer                 bool   `json:"isCustomer"`
	ComplainedBefore           bool   `json:"complainedBefore"`
	PreviousTrackingNumber     string `json:"PreviousTrackingNumber"`
	PreviousCommunicationModel string `json:"PreviousCommunicationModel"`
	PreviousContactFirstName   string `json:"previousContactFirstName"`
	PreviousContactLastName    string `json:"PreviousContactLastName"`
	PreviousContactEmail       string `json:"PreviousContactEmail"`
	PreviousContactPhone       string `json:"previousContactPhone"`
	OrganizationName           string `json:"organizationName"`
	OrganizationEmail          string `json:"organizationEmail"`
	OrganizationPhone          string `json:"organizationPhone"`
	OrganizationAddress        string `json:"organizationAddress"`
}

func (r CreateComplaintRequest) Validate() error {
	if r.ComplaintTypeID == "" {
		return fmt.Errorf("complaint type id is required")
	}
	if r.ComplainedBefore {
		if r.PreviousTrackingNumber == "" {
			return fmt.Errorf("previous_tracking_number is required")
		}
		if r.PreviousCommunicationModel == "" {
			return fmt.Errorf("previous_communication_model is required")
		}
		if r.PreviousContactFirstName == "" || r.PreviousContactLastName == "" {
			return fmt.Errorf("previous contact first and last name are required")
		}
	}

	if r.OrganizationID == "" {
		if strings.TrimSpace(r.OrganizationName) == "" {
			return fmt.Errorf("organization_name is required when registry_id is not provided")
		}
		if strings.TrimSpace(r.OrganizationEmail) == "" {
			return fmt.Errorf("organization_email is required when registry_id is not provided")
		}
		if strings.TrimSpace(r.OrganizationAddress) == "" {
			return fmt.Errorf("organization_address is required when registry_id is not provided")
		}
		if strings.TrimSpace(r.OrganizationPhone) == "" {
			return fmt.Errorf("organization_phone is required when registry_id is not provided")
		}
	}
	return nil
}

type PersonMakingComplaintRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	FirstName      string `json:"firstName"`
	LastName       string `json:"lastName"`
	EmailAddress   string `json:"emailAddress"`
	PhoneNumber    string `json:"phoneNumber"`
	AgeBracket     string `json:"ageBracket"`
	Gender         string `json:"gender"`
	VillageID      string `json:"villageId"`
	Street         string `json:"street"`
	SubmissionType string `json:"submissionType"`
}

func (r PersonMakingComplaintRequest) Validate() error {
	if r.TrackingNumber == "" {
		return fmt.Errorf("trackingNumber is required")
	}
	if r.FirstName == "" {
		return fmt.Errorf("firstName is required")
	}
	if r.LastName == "" {
		return fmt.Errorf("lastName is required")
	}
	if r.EmailAddress == "" {
		return fmt.Errorf("email address is required")
	}
	if r.PhoneNumber == "" {
		return fmt.Errorf("phoneNumber is required")
	}
	if r.AgeBracket == "" {
		return fmt.Errorf("age bracket is required")
	}
	if r.Gender == "" {
		return fmt.Errorf("gender is required")
	}
	if r.VillageID == "" {
		return fmt.Errorf("villageId is required")
	}
	if r.Street == "" {
		return fmt.Errorf("street is required")
	}
	validSubmissionTypes := map[string]bool{
		"On my own behalf":    true,
		"As an attorney":      true,
		"As a guardian":       true,
		"As a representative": true,
	}
	if !validSubmissionTypes[r.SubmissionType] {
		return fmt.Errorf("invalid submissionType")
	}
	return nil
}

type PersonalDataAffectedRequest struct {
	TrackingNumber string                            `json:"trackingNumber"`
	DataCategories []utils.SingleDataCategoryRequest `json:"dataCategories"`
}

func (r PersonalDataAffectedRequest) Validate() error {
	if r.TrackingNumber == "" {
		return fmt.Errorf("trackingNumber is required")
	}

	if len(r.DataCategories) < 1 {
		return fmt.Errorf("dataCategories is required")
	}
	return nil
}

type ComplaintAttachmentRequest struct {
	TrackingNumber string `json:"trackingNumber" validate:"required"`
	Key            string `json:"key" validate:"required"`
	FileName       string `json:"fileName" validate:"required"`
}

func (r ComplaintAttachmentRequest) Validate() error {
	if r.TrackingNumber == "" {
		return fmt.Errorf("trackingNumber is required")
	}
	if r.Key == "" {
		return fmt.Errorf("key is required")
	}
	if r.FileName == "" {
		return fmt.Errorf("fileName is required")
	}
	return nil
}

type SubmitComplaintRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type ResolvedIssue struct {
	Title                  string `json:"title"`
	ComplainantsSubmission string `json:"complainantsSubmission"`
	RespondentSubmission   string `json:"respondentSubmission"`
	Determination          string `json:"determination"`
}

type LetterContent struct {
	BackgroundFacts []string        `json:"backgroundFacts"`
	Issues          []string        `json:"issues"`
	ResolvedIssues  []ResolvedIssue `json:"resolvedIssues"`
	Declarations    []string        `json:"declarations"`
	Orders          []string        `json:"orders"`
}

type ApproveComplaintRequest struct {
	TaskID        string        `json:"taskId"`
	Comment       string        `json:"comment"`
	LetterContent LetterContent `json:"letterContent"`
}
