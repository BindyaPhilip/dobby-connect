package certification

import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

// Certification API Swagger Documentation

// @Summary		Save Certification
// @Description	Create or update a Certification
// @Tags			Certification
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		CertificationRequest	true	"Certification data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/certification [post]
func _() {}

// @Summary		Get Certification
// @Description	Get Certification details by tracking number
// @Tags			Certification
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	CertificationResponse	"Certification details"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Certification not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/certification/list [get]
func _() {}

// @Summary		Submit Certification
// @Description	Submit a Certification for review
// @Tags			Certification
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitCertificationRequest	true	"Submission data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		404		{object}	map[string]string			"Certification not found"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/certification/submit [post]
func _() {}

// @Summary		Get User's Certifications
// @Description	Get paginated list of Certifications for the authenticated user
// @Tags			Certification
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated Certifications"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/certification/user [get]
func _() {}

// @Summary		Get All Certifications
// @Description	Get paginated list of all Certifications (Admin/Compliance Officer)
// @Tags			Certification
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated Certifications"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		403			{object}	map[string]string		"Forbidden"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/certification [get]
func _() {}
