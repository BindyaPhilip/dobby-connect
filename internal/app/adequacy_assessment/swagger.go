package adequacy_assessment

import _ "github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"

// @Summary		Save Background Information
// @Description	Save or update DPIA background information
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		BackgroundInformationRequest	true	"DPIA background information data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/dpia/background-information [post]
func _() {}

// @Summary		Save Privacy Assessment
// @Description	Save or update DPIA privacy assessment
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		PrivacyAssessmentRequest	true	"DPIA privacy assessment data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/dpia/privacy-assessment [post]
func _() {}

// @Summary		Save Scope of Processing
// @Description	Save or update DPIA scope of processing
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ScopeOfProcessingRequest	true	"DPIA scope of processing data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/dpia/scope-of-processing [post]
func _() {}

// @Summary		Save Nature of Processing
// @Description	Save or update DPIA nature of processing
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		NatureOfDataProcessingRequest	true	"DPIA nature of processing data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/dpia/nature-of-processing [post]
func _() {}

// @Summary		Save Context of Processing
// @Description	Save or update DPIA context of processing
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ContextOfProcessingRequest	true	"DPIA context of processing data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/dpia/context-of-processing [post]
func _() {}

// @Summary		Save Consultation and Rights
// @Description	Save or update DPIA consultation and rights
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ConsultationAndRightsRequest	true	"DPIA consultation and rights data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/dpia/consultation-and-rights [post]
func _() {}

// @Summary		Save Risk Assessment Matrix
// @Description	Save or update DPIA risk assessment matrix
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		RiskAssessmentMatrixRequest	true	"DPIA risk assessment matrix data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/dpia/risk-assessment-matrix [post]
func _() {}

// @Summary		Save Attachments
// @Description	Save DPIA attachments and documents
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		attachments.AttachmentUploadRequest	true	"DPIA attachments data"
// @Success		200		{object}	map[string]string					"Returns tracking number"
// @Failure		400		{object}	map[string]string					"Invalid request"
// @Failure		401		{object}	map[string]string					"Unauthorized"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/dpia/attachments [post]
func _() {}

// @Summary		Submit DPIA
// @Description	Submit DPIA for review and approval
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitRequest		true	"DPIA submission data"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/dpia/submit [post]
func _() {}

// @Summary		Get Background Information
// @Description	Get DPIA background information by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	BackgroundInformationResponse	"DPIA background information"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Background information not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/dpia/background-information [get]
func _() {}

// @Summary		Get Privacy Assessment
// @Description	Get DPIA privacy assessment by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	PrivacyAssessmentResponse	"DPIA privacy assessment"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Privacy assessment not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/dpia/privacy-assessment [get]
func _() {}

// @Summary		Get Scope of Processing
// @Description	Get DPIA scope of processing by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	ScopeOfProcessingResponse	"DPIA scope of processing"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Scope of processing not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/dpia/scope-of-processing [get]
func _() {}

// @Summary		Get Nature of Processing
// @Description	Get DPIA nature of processing by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	NatureOfDataProcessingResponse	"DPIA nature of processing"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Nature of processing not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/dpia/nature-of-processing [get]
func _() {}

// @Summary		Get Context of Processing
// @Description	Get DPIA context of processing by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	ContextOfProcessingResponse	"DPIA context of processing"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Context of processing not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/dpia/context-of-processing [get]
func _() {}

// @Summary		Get Consultation and Rights
// @Description	Get DPIA consultation and rights by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	ConsultationAndRightsResponse	"DPIA consultation and rights"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Consultation and rights not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/dpia/consultation-and-rights [get]
func _() {}

// @Summary		Get Risk Assessment Matrix
// @Description	Get DPIA risk assessment matrix by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	RiskAssessmentMatrixResponse	"DPIA risk assessment matrix"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Risk assessment matrix not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/dpia/risk-assessment-matrix [get]
func _() {}

// @Summary		Get Attachments
// @Description	Get DPIA attachments by tracking number
// @Tags			DPIA
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string								true	"Tracking number"
// @Success		200				{object}	attachments.AttachmentUploadResponse	"DPIA attachments"
// @Failure		400				{object}	map[string]string					"Invalid tracking number"
// @Failure		401				{object}	map[string]string					"Unauthorized"
// @Failure		404				{object}	map[string]string					"Attachments not found"
// @Failure		500				{object}	map[string]string					"Internal server error"
// @Router			/dpia/attachments [get]
func _() {}
