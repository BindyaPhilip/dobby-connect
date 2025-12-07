package deregistration

import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

// DeRegistrationService API Swagger Documentation

// @Summary		Save DeRegistrationService
// @Description	Create or update a DeRegistrationService
// @Tags			DeRegistrationService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DeRegistrationRequest	true	"DeRegistrationService data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/deregistration [post]
func _() {}

// @Summary		Get DeRegistrationService
// @Description	Get DeRegistrationService details by tracking number
// @Tags			DeRegistrationService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	DeRegistrationResponse	"DeRegistrationService details"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"DeRegistrationService not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/deregistration/list [get]
func _() {}

// @Summary		Submit DeRegistrationService
// @Description	Submit a DeRegistrationService for review
// @Tags			DeRegistrationService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitDeRegistrationRequest	true	"Submission data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		404		{object}	map[string]string			"DeRegistrationService not found"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/deregistration/submit [post]
func _() {}

// @Summary		Get User's DeRegistrations
// @Description	Get paginated list of DeRegistrations for the authenticated user
// @Tags			DeRegistrationService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated DeRegistrations"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/deregistration/user [get]
func _() {}

// @Summary		Get All DeRegistrations
// @Description	Get paginated list of all DeRegistrations (Admin/Compliance Officer)
// @Tags			DeRegistrationService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated DeRegistrations"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		403			{object}	map[string]string		"Forbidden"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/deregistration [get]
func _() {}
