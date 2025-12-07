package remedial_action

import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

// Remedial Action Plan API Swagger Documentation

// @Summary		Save Remedial Action Plan
// @Description	Create or update a remedial action plan
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		RemedialActionPlanRequest	true	"Remedial action plan data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/remedial-action-plans [post]
func _() {}

// @Summary		Get Remedial Action Plan
// @Description	Get remedial action plan details by tracking number
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	RemedialActionPlanResponse	"Remedial action plan details"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Remedial action plan not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/remedial-action-plans/list [get]
func _() {}

// @Summary		Submit Remedial Action Plan
// @Description	Submit a remedial action plan for review
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitRemedialActionPlanRequest	true	"Submission data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		404		{object}	map[string]string				"Remedial action plan not found"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/remedial-action-plans/submit [post]
func _() {}

// @Summary		Get User's Remedial Action Plans
// @Description	Get paginated list of remedial action plans for the authenticated user
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated remedial action plans"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/remedial-action-plans/user [get]
func _() {}

// @Summary		Get All Remedial Action Plans
// @Description	Get paginated list of all remedial action plans (Admin/Compliance Officer)
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			limit		query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Filter by status"
// @Param			startDate	query		string					false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string					false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	httpRequests.Pagination	"Paginated remedial action plans"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		403			{object}	map[string]string		"Forbidden"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/remedial-action-plans [get]
func _() {}
