package billing

import (
	"github.com/google/uuid"
)

type BillItemResponse struct {
	ID        uuid.UUID `json:"id"`
	BillID    uuid.UUID `json:"billId"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Quantity  int64     `json:"quantity"`
	UnitCost  float64   `json:"unitCost"`
	Total     float64   `json:"total"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
}

type BillResponse struct {
	ID            uuid.UUID          `json:"id"`
	ApplicationID uuid.UUID          `json:"applicationId"`
	TaxHeadID     uuid.UUID          `json:"taxHeadId"`
	Reference     string             `json:"reference"`
	TaxHeadName   string             `json:"taxHeadName"`
	TaxHeadCode   string             `json:"taxHeadCode"`
	GrandTotal    float64            `json:"grandTotal"`
	Currency      string             `json:"currency"`
	Items         []BillItemResponse `json:"items"`
	CreatedAt     string             `json:"createdAt"`
	UpdatedAt     string             `json:"updatedAt"`
}
