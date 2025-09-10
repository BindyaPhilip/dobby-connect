package notifications

type SendNotificationPayload struct {
	Template    string         `json:"template"`
	Recipients  []Recipient    `json:"recipients" validate:"required,min=1"`
	Mediums     []string       `json:"mediums"`
	Data        map[string]any `json:"data,omitempty"`
	Attachments []string       `json:"attachments,omitempty"`
}

type Recipient struct {
	Name    string `json:"name,omitempty"    validator:"omitempty"`
	Phone   string `json:"phone,omitempty"   validator:"omitempty"`
	Email   string `json:"email,omitempty"   validator:"omitempty,email"`
	Country string `json:"country,omitempty" validator:"omitempty,iso3166_1_alpha2"`
}
