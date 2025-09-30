package registration

import "github.com/google/uuid"

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type RegistrationResponse struct {
	TrackingNumber     string     `json:"trackingNumber"`
	Status             string     `json:"status"`
	Email              string     `json:"email"`
	Phone              string     `json:"phone"`
	ClassificationId   uuid.UUID  `json:"classificationId"`
	Classification     string     `json:"classification"`
	PrimaryRegulatorId *uuid.UUID `json:"primaryRegulatorId"`
	PrimaryRegulator   *string    `json:"primaryRegulator"`
	IsBanking          bool       `json:"isBanking"`
	VillageId          uuid.UUID  `json:"villageId"`
	Village            string     `json:"village"`
	StreetAddress      string     `json:"streetAddress"`
	Category           string     `json:"category"`
	NatureOfBusinessId uuid.UUID  `json:"natureOfBusinessId"`
	NatureOfBusiness   string     `json:"natureOfBusiness"`
	Type               string     `json:"type"`
	CreatedAt          string     `json:"createdAt"`
	UpdatedAt          string     `json:"updatedAt"`
}

type DataCollectionPurposeResponse struct {
	TrackingNumber         string    `json:"trackingNumber"`
	Purpose                string    `json:"purpose"`
	LawForDataCollectionId uuid.UUID `json:"lawForDataCollectionId"`
	LawForDataCollection   string    `json:"lawForDataCollection"`
	TotalRecords           int64     `json:"totalRecords"`
	PercentageAnnualGrowth float32   `json:"percentageAnnualGrowth"`
	RetentionPeriod        int64     `json:"retentionPeriod"`
}
