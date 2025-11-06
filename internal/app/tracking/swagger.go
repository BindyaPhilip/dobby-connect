package tracking

// GetTracking retrieves tracking information for a given tracking number
//
//	@Summary		Get tracking information
//	@Description	Retrieve the status history and details for a specific tracking number
//	@Param			trackingNumber	query	string	true	"Tracking number"
//	@Tags			Tracking
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		TrackingResponse	"Successfully retrieved tracking information"
//	@Failure		400	{object}	map[string]string		"Invalid request parameters"
//	@Failure		404	{object}	map[string]string		"Tracking number not found"
//	@Failure		500	{object}	map[string]string		"Internal server error"
//	@Router			/tracking [get]
func _() {}
