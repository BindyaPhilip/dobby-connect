package adequacy_assessment

import _ "github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"
import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

//
// ==========================
// SAVE / UPDATE
// ==========================

// @Summary		Save Compliance Requirements
// @Description	Create or update adequacy assessment compliance requirements
// @Tags			Adequacy Assessment
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		AssessmentRequirementRequest	true	"Compliance requirements payload"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Validation error"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/adequacy-assessment/requirements [post]
func _() {}

// @Summary		Save Due Diligence
// @Description	Create or update adequacy assessment due diligence
// @Tags			Adequacy Assessment
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DueDiligenceRequest	true	"Due diligence payload"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Validation error"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/due-diligence [post]
func _() {}

// @Summary		Save Attachments
// @Description	Upload adequacy assessment attachments
// @Tags			Adequacy Assessment
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		attachments.AttachmentUploadRequest	true	"Attachments payload"
// @Success		200		{object}	map[string]string					"Returns tracking number"
// @Failure		400		{object}	map[string]string					"Validation error"
// @Failure		401		{object}	map[string]string					"Unauthorized"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/adequacy-assessment/attachments [post]
func _() {}

// @Summary		Submit Adequacy Assessment
// @Description	Submit adequacy assessment for review
// @Tags			Adequacy Assessment
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitRequest		true	"Submission payload"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid state"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/submit [post]
func _() {}

//
// ==========================
// FETCH (SINGLE)
// ==========================

// @Summary		Get Compliance Requirements
// @Description	Get adequacy assessment compliance requirements by tracking number
// @Tags			Adequacy Assessment
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string	true	"Tracking number"
// @Success		200				{object}	AssessmentRequirementResponse
// @Failure		400				{object}	map[string]string	"Invalid tracking number"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		404				{object}	map[string]string	"Not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/requirements [get]
func _() {}

// @Summary		Get Due Diligence
// @Description	Get adequacy assessment due diligence by tracking number
// @Tags			Adequacy Assessment
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string	true	"Tracking number"
// @Success		200				{object}	DueDiligenceResponse
// @Failure		400				{object}	map[string]string	"Invalid tracking number"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		404				{object}	map[string]string	"Not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/due-diligence [get]
func _() {}

// @Summary		Get Attachments
// @Description	Get adequacy assessment attachments by tracking number
// @Tags			Adequacy Assessment
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string	true	"Tracking number"
// @Success		200				{object}	attachments.AttachmentUploadResponse
// @Failure		400				{object}	map[string]string	"Invalid tracking number"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		404				{object}	map[string]string	"Not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/attachments [get]
func _() {}

//
// ==========================
// LISTING / PAGINATION
// ==========================

// @Summary		List User Adequacy Assessments
// @Description	Get paginated adequacy assessment applications for current user
// @Tags			Adequacy Assessment
// @Produce		json
// @Security		BearerAuth
// @Param			page	query		int		false	"Page number"
// @Param			limit	query		int		false	"Page size"
// @Param			search	query		string	false	"Search"
// @Param			status	query		string	false	"Application status"
// @Success		200		{object}	httpRequests.Pagination
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/user [get]
func _() {}

// @Summary		List All Adequacy Assessments
// @Description	Get paginated adequacy assessment applications (admin)
// @Tags			Adequacy Assessment
// @Produce		json
// @Security		BearerAuth
// @Param			page	query		int		false	"Page number"
// @Param			limit	query		int		false	"Page size"
// @Param			search	query		string	false	"Search"
// @Param			status	query		string	false	"Application status"
// @Success		200		{object}	httpRequests.Pagination
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/adequacy-assessment/list [get]
func _() {}
