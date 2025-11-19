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

// @Summary		Approve Remedial Action Plan
// @Description	Approve a remedial action plan (Compliance Officer/Director)
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ApproveRemedialActionPlanRequest	true	"Approval data"
// @Success		200		{object}	map[string]string					"Returns tracking number"
// @Failure		400		{object}	map[string]string					"Invalid request"
// @Failure		401		{object}	map[string]string					"Unauthorized"
// @Failure		403		{object}	map[string]string					"Forbidden - task doesn't belong to user"
// @Failure		404		{object}	map[string]string					"Task or application not found"
// @Failure		409		{object}	map[string]string					"Task already approved"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/remedial-action-plans/approve [post]
func _() {}

// @Summary		Query Remedial Action Plan
// @Description	Query/request changes for a remedial action plan
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		QueryRemedialActionPlanRequest	true	"Query data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		403		{object}	map[string]string				"Forbidden - task doesn't belong to user"
// @Failure		404		{object}	map[string]string				"Task or application not found"
// @Failure		409		{object}	map[string]string				"Task already approved"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/remedial-action-plans/query [post]
func _() {}

// @Summary		Get Query Responses
// @Description	Get query responses for a remedial action plan
// @Tags			RemedialActionPlan
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			applicationId	query		string				true	"Application ID"
// @Success		200				{object}	[]QueryResponse		"List of query responses"
// @Failure		400				{object}	map[string]string	"Invalid application ID"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/remedial-action-plans/query-responses [get]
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
