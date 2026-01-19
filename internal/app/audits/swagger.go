package audit

import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

// AuditService API Swagger Documentation

// @Summary		Save AuditService
// @Description	Create or update a AuditService
// @Tags			AuditService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		AuditRequest	true	"AuditService data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/audit [post]
func _() {}

// @Summary		Get AuditService
// @Description	Get AuditService details by tracking number
// @Tags			AuditService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	AuditResponse	"AuditService details"
// @Failure		400	{object}	map[string]string		"Invalid tracking number"
// @Failure		401	{object}	map[string]string		"Unauthorized"
// @Failure		404	{object}	map[string]string		"AuditService not found"
// @Failure		500	{object}	map[string]string		"Internal server error"
// @Router			/audit/list [get]
func _() {}

// @Summary		Submit AuditService
// @Description	Submit a AuditService for review
// @Tags			AuditService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitAuditRequest	true	"Submission data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		404		{object}	map[string]string			"AuditService not found"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/audit/submit [post]
func _() {}

// @Summary		Get User's Audits
// @Description	Get paginated list of Audits for the authenticated user
// @Tags			AuditService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated Audits"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/audit/user [get]
func _() {}

// @Summary		Get All Audits
// @Description	Get paginated list of all Audits (Admin/Compliance Officer)
// @Tags			AuditService
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated Audits"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		403			{object}	map[string]string		"Forbidden"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/audit [get]
func _() {}
