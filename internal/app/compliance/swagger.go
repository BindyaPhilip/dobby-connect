package compliance

// Compliance API Swagger Documentation

// @Summary		Create or Update Compliance Report
// @Description	Create a new compliance report or update an existing one
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceInitRequest	true	"Compliance report data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/init [post]
func _() {}

// @Summary		Save PDPO Registration Details
// @Description	Save or update PDPO registration details for compliance
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplaincePdpoRegistration	true	"PDPO registration details"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Cannot update in current status"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/pdpo-registration [post]
func _() {}

// @Summary		Save Leadership and Oversight
// @Description	Save or update leadership and oversight structure
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceLeadershipAndOversightRequest	true	"Leadership and oversight data"
// @Success		200		{object}	map[string]string						"Returns tracking number"
// @Failure		400		{object}	map[string]string						"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string						"Unauthorized"
// @Failure		403		{object}	map[string]string						"Cannot update in current status"
// @Failure		500		{object}	map[string]string						"Internal server error"
// @Router			/compliance/leadership-and-oversight [post]
func _() {}

// @Summary		Save Policies and Procedures
// @Description	Save or update policies, notices and procedures
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceNoticesPolicyProcedureRequest	true	"Policies and procedures data"
// @Success		200		{object}	map[string]string						"Returns tracking number"
// @Failure		400		{object}	map[string]string						"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string						"Unauthorized"
// @Failure		403		{object}	map[string]string						"Cannot update in current status"
// @Failure		500		{object}	map[string]string						"Internal server error"
// @Router			/compliance/policies [post]
func _() {}

// @Summary		Save Training and Awareness
// @Description	Save or update training and awareness programs
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceTrainingAwarenessRequest	true	"Training and awareness data"
// @Success		200		{object}	map[string]string					"Returns tracking number"
// @Failure		400		{object}	map[string]string					"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string					"Unauthorized"
// @Failure		403		{object}	map[string]string					"Cannot update in current status"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/compliance/training-awareness [post]
func _() {}

// @Summary		Save Complaints Information
// @Description	Save or update complaints received and handling
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplianceComplaintRequest	true	"Complaints data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Cannot update in current status"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/complaints [post]
func _() {}

// @Summary		Save Data Breaches Information
// @Description	Save or update data breaches information
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplianceBreachRequest	true	"Data breaches data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		403		{object}	map[string]string		"Cannot update in current status"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/breaches [post]
func _() {}

// @Summary		Save Impact Assessment
// @Description	Save or update data protection impact assessments
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplianceImpactAssessmentRequest	true	"Impact assessment data"
// @Success		200		{object}	map[string]string					"Returns tracking number"
// @Failure		400		{object}	map[string]string					"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string					"Unauthorized"
// @Failure		403		{object}	map[string]string					"Cannot update in current status"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/compliance/impact-assessment [post]
func _() {}

// @Summary		Save Audit Information
// @Description	Save or update compliance audit information
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplianceAuditRequest	true	"Audit data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		403		{object}	map[string]string		"Cannot update in current status"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/audits [post]
func _() {}

// @Summary		Save Conclusion
// @Description	Save or update compliance report conclusion
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceConclusionRequest	true	"Conclusion data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Cannot update in current status"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/conclusion [post]
func _() {}

// @Summary		Save Attachments
// @Description	Save compliance report attachments
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ComplainceAttachmentsRequest	true	"Attachments data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request or tracking number"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		403		{object}	map[string]string				"Cannot update in current status"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/compliance/attachments [post]
func _() {}

// @Summary		Approve Compliance (Legal)
// @Description	Legal approval for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ApproveComplianceRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns success message"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Forbidden"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/approve-compliance [post]
func _() {}

// @Summary		Approve Compliance (Technical)
// @Description	Technical approval for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ApproveComplianceRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns success message"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Forbidden"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/approve-technical [post]
func _() {}

// @Summary		Approve Compliance (Director)
// @Description	Director approval for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		ApproveComplianceRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns success message"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		403		{object}	map[string]string			"Forbidden"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/compliance/approve-director [post]
func _() {}

// @Summary		Query Compliance (Director)
// @Description	Director query for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		QueryComplianceRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns success message"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		403		{object}	map[string]string		"Forbidden"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/query-director [post]
func _() {}

// @Summary		Query Compliance (Legal)
// @Description	Legal query for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		QueryComplianceRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns success message"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		403		{object}	map[string]string		"Forbidden"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/query-compliance [post]
func _() {}

// @Summary		Query Compliance (Technical)
// @Description	Technical query for compliance report
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Param			request	body		QueryComplianceRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns success message"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		403		{object}	map[string]string		"Forbidden"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/compliance/query-technical [post]
func _() {}

// @Summary		Get Compliance Report
// @Description	Get main compliance report details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	ComplainceInitResponse	"Compliance report details"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Compliance report not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/compliance [get]
func _() {}

// @Summary		Get PDPO Registration Details
// @Description	Get PDPO registration details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string								true	"Tracking number"
// @Success		200				{object}	ComplaincePdpoRegistrationResponse	"PDPO registration details"
// @Failure		400				{object}	map[string]string					"Invalid tracking number"
// @Failure		401				{object}	map[string]string					"Unauthorized"
// @Failure		404				{object}	map[string]string					"PDPO registration not found"
// @Failure		500				{object}	map[string]string					"Internal server error"
// @Router			/compliance/pdpo-registration [get]
func _() {}

// @Summary		Get Leadership and Oversight
// @Description	Get leadership and oversight details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string										true	"Tracking number"
// @Success		200				{object}	ComplainceLeadershipAndOversightResponse	"Leadership and oversight details"
// @Failure		400				{object}	map[string]string							"Invalid tracking number"
// @Failure		401				{object}	map[string]string							"Unauthorized"
// @Failure		404				{object}	map[string]string							"Leadership details not found"
// @Failure		500				{object}	map[string]string							"Internal server error"
// @Router			/compliance/leadership-and-oversight [get]
func _() {}

// @Summary		Get Policies and Procedures
// @Description	Get policies and procedures details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string										true	"Tracking number"
// @Success		200				{object}	ComplainceNoticesPolicyProcedureResponse	"Policies and procedures details"
// @Failure		400				{object}	map[string]string							"Invalid tracking number"
// @Failure		401				{object}	map[string]string							"Unauthorized"
// @Failure		404				{object}	map[string]string							"Policies not found"
// @Failure		500				{object}	map[string]string							"Internal server error"
// @Router			/compliance/policies [get]
func _() {}

// @Summary		Get Training and Awareness
// @Description	Get training and awareness details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string								true	"Tracking number"
// @Success		200				{object}	ComplainceTrainingAwarenessResponse	"Training and awareness details"
// @Failure		400				{object}	map[string]string					"Invalid tracking number"
// @Failure		401				{object}	map[string]string					"Unauthorized"
// @Failure		404				{object}	map[string]string					"Training details not found"
// @Failure		500				{object}	map[string]string					"Internal server error"
// @Router			/compliance/training-awareness [get]
func _() {}

// @Summary		Get Complaints Information
// @Description	Get complaints details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	ComplianceComplaintResponse	"Complaints details"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Complaints not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/compliance/complaints [get]
func _() {}

// @Summary		Get Data Breaches Information
// @Description	Get data breaches details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	ComplianceBreachResponse	"Data breaches details"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Breaches not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/compliance/breaches [get]
func _() {}

// @Summary		Get Impact Assessment
// @Description	Get impact assessment details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string								true	"Tracking number"
// @Success		200				{object}	ComplianceImpactAssessmentResponse	"Impact assessment details"
// @Failure		400				{object}	map[string]string					"Invalid tracking number"
// @Failure		401				{object}	map[string]string					"Unauthorized"
// @Failure		404				{object}	map[string]string					"Impact assessment not found"
// @Failure		500				{object}	map[string]string					"Internal server error"
// @Router			/compliance/impact-assessment [get]
func _() {}

// @Summary		Get Audit Information
// @Description	Get audit details by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	ComplianceAuditResponse	"Audit details"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Audit not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/compliance/audits [get]
func _() {}

// @Summary		Get Conclusion
// @Description	Get compliance conclusion by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	ComplainceConclusionResponse	"Conclusion details"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Conclusion not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/compliance/conclusion [get]
func _() {}

// @Summary		Get Attachments
// @Description	Get compliance attachments by tracking number
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	ComplainceAttachmentsResponse	"Compliance attachments"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Attachments not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/compliance/attachments [get]
func _() {}

// @Summary		Get All Compliances
// @Description	Get all compliance reports with pagination
// @Tags			Compliance
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int						false	"Page number"	default(1)
// @Param			pageSize	query		int						false	"Page size"		default(10)
// @Param			search		query		string					false	"Search term"
// @Success		200			{object}	map[string]string	"Paginated compliance reports"
// @Failure		400			{object}	map[string]string		"Invalid request parameters"
// @Failure		401			{object}	map[string]string		"Unauthorized"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/compliance/list [get]
func _() {}
