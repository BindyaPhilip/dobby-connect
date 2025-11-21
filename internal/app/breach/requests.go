package breach

import (
	"fmt"
	"strings"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/pkg/utils"
)

type CreateBreachRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type BreachDetailsAndSubjectsRequest struct {
	TrackingNumber        string                            `json:"trackingNumber"`
	BreachDate            string                            `json:"breachDate"`
	Details               string                            `json:"details"`
	LikelyCauses          string                            `json:"likelyCauses"`
	AffectedDataSubjects  int32                             `json:"affectedDataSubjects"`
	IndividualsAware      bool                              `json:"individualsAware"`
	AwarenessMethod       string                            `json:"awarenessMethod"`
	AwarenessDetails      string                            `json:"awarenessDetails"`
	IndividualsComplained bool                              `json:"individualsComplained"`
	ComplaintDetails      string                            `json:"complaintDetails"`
	ReportedToAuthorities bool                              `json:"reportedToAuthorities"`
	DataSubjects          []utils.SingleDataCategoryRequest `json:"dataSubjects"`
	PersonalDataAffected  []utils.SingleDataCategoryRequest `json:"personalDataAffected"`
}

func (r BreachDetailsAndSubjectsRequest) Validate() error {
	if strings.TrimSpace(r.TrackingNumber) == "" {
		return fmt.Errorf("trackingNumber is required")
	}
	if len(r.DataSubjects) == 0 {
		return fmt.Errorf("dataSubjects are required")
	}
	if len(r.PersonalDataAffected) == 0 {
		return fmt.Errorf("personalDataAffected is required")
	}

	return nil
}

type ContainmentRecoveryRequest struct {
	TrackingNumber         string              `json:"trackingNumber"`
	MeasuresBeforeBreach   string              `json:"measuresBeforeBreach"`
	PreventiveMeasures     []PreventiveMeasure `json:"preventiveMeasures"`
	RemedialActions        string              `json:"remedialActions"`
	MinimizedEffectTaken   bool                `json:"minimizedEffectTaken"`
	MinimizedEffectDetails string              `json:"minimizedEffectDetails"`
	DataRecovered          bool                `json:"dataRecovered"`
	DataRecoveryDetails    string              `json:"dataRecoveryDetails"`
}

func (r ContainmentRecoveryRequest) Validate() error {
	if strings.TrimSpace(r.TrackingNumber) == "" {
		return fmt.Errorf(
			"trackingNumber is required")
	}
	if strings.TrimSpace(r.MeasuresBeforeBreach) == "" {
		return fmt.Errorf(
			"measuresBeforeBreach is required")
	}
	if strings.TrimSpace(r.RemedialActions) == "" {
		return fmt.Errorf(
			"remedialActions is required")
	}
	if len(r.PreventiveMeasures) == 0 {
		return fmt.Errorf(
			"at least one preventive measure is required")
	}

	for i, pm := range r.PreventiveMeasures {
		if strings.TrimSpace(pm.Description) == "" {
			return fmt.Errorf(
				"preventiveMeasures[%d].description is required", i)
		}
		if strings.TrimSpace(pm.ImplementationDate) == "" {
			return fmt.Errorf(
				"preventiveMeasures[%d].implementationDate is required", i)
		}
		if _, err := time.Parse("2006-01-02", pm.ImplementationDate); err != nil {
			return fmt.Errorf(
				"preventiveMeasures[%d].implementationDate must be in YYYY-MM-DD format: %w", i, err)
		}
	}
	return nil
}

type PreventiveMeasure struct {
	Description        string `json:"description" validate:"required"`
	ImplementationDate string `json:"implementationDate" validate:"required"`
}

type BreachConsequenceRequest struct {
	TrackingNumber     string   `json:"trackingNumber"`
	ConsequenceTypeIDs []string `json:"consequenceTypeIds"`
	Notes              string   `json:"notes"`
}

func (r BreachConsequenceRequest) Validate() error {
	if strings.TrimSpace(r.TrackingNumber) == "" {
		return fmt.Errorf("trackingNumber is required")
	}
	if len(r.ConsequenceTypeIDs) == 0 {
		return fmt.Errorf("at least one consequenceTypeId is required")
	}
	return nil
}

type BreachPotentialHarmsRequest struct {
	TrackingNumber string   `json:"trackingNumber"`
	HarmIDs        []string `json:"harmIds"`
	FirstName      string   `json:"firstName"`
	LastName       string   `json:"lastName"`
}

func (r BreachPotentialHarmsRequest) Validate() error {
	if strings.TrimSpace(r.TrackingNumber) == "" {
		return fmt.Errorf("trackingNumber is required")
	}
	if len(r.HarmIDs) == 0 {
		return fmt.Errorf("at least one harm_id is required")
	}
	if strings.TrimSpace(r.FirstName) == "" {
		return fmt.Errorf("firstName is required")
	}
	if strings.TrimSpace(r.LastName) == "" {
		return fmt.Errorf("lastName is required")
	}
	return nil
}

type CreateBreachAttachmentRequest struct {
	TrackingNumber string `json:"trackingNumber"`
	Key            string `json:"key"`
	FileName       string `json:"fileName"`
}

type SubmitBreachRequest struct {
	TrackingNumber string `json:"trackingNumber"`
}

type ApproveBreachRequest struct {
	TaskID  string `json:"taskId"`
	Comment string `json:"comment"`
}
