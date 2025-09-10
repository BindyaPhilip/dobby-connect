package registration

type BookingResponse struct {
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	TrackingNumber string `json:"trackingNumber"`
}
