package complaints

// @Summary		Create a Complaint
// @Description	Create a new complaint. This will create a draft application and return the tracking number. Organization is optional.
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			request	body		CreateComplaintRequest	true	"Complaint request payload"
// @Success		200		{object}	string					"Returns application tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request (validation error)"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/complaints [post]
func _() {}

// @Summary		List Complaint Types
// @Description	Retrieve all seeded complaint types
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Success		200	{array}		ComplaintTypeResponse	"List of complaint types"
// @Failure		401	{object}	map[string]string		"Unauthorized"
// @Failure		500	{object}	map[string]string		"Internal server error"
// @Router			/complaints/types [get]
func _() {}

// @Summary		Get Complaint by Tracking Number
// @Description	Retrieve full complaint details using a tracking number
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			trackingNumber	path		string					true	"Tracking Number of the complaint"
// @Success		200				{object}	GetComplaintResponse	"Complaint details"
// @Failure		400				{object}	map[string]string		"Bad Request - Invalid tracking number"
// @Failure		404				{object}	map[string]string		"Complaint not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/complaints [get]
func _() {}

// @Summary		Create Person Making Complaint
// @Description	Add a person making a complaint using a complaint's tracking number. All fields are required.
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			payload	body		CreatePersonMakingComplaintRequest	true	"Person Making Complaint payload"
// @Success		200		{object}	string								"Returns the tracking number of the complaint"
// @Failure		400		{object}	map[string]string					"Bad Request - Validation error"
// @Failure		404		{object}	map[string]string					"Complaint not found"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/complaints/person [post]
func _() {}

// GetPersonMakingComplaintByTrackingNumber godoc
//
//	@Summary		Get Person Making Complaint by Tracking Number
//	@Description	Retrieve the person making the complaint associated with a complaint tracking number
//	@Tags			Complaints
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	path		string								true	"Tracking Number of the complaint"
//	@Success		200				{object}	GetPersonMakingComplaintResponse	"Person making complaint details"
//	@Failure		400				{object}	map[string]string					"Bad Request - Invalid tracking number"
//	@Failure		404				{object}	map[string]string					"Not Found - Complaint or person making complaint not found"
//	@Failure		500				{object}	map[string]string					"Internal server error"
//	@Router			/complaints/person [get]
func _() {}

// @Summary		Save Personal Data Affected
// @Description	Save personal data affected for a complaint identified by tracking number
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			request	body		PersonalDataAffectedRequest	true	"Personal data affected request"
// @Success		200		{string}	string						"Tracking number of the complaint"
// @Failure		400		{object}	map[string]string			"Bad Request - validation error"
// @Failure		404		{object}	map[string]string			"Complaint not found"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/complaints/personal-data-affected [post]
func _() {}

// GetPersonalDataAffectedByTrackingNumber godoc
//
//	@Summary		Get Personal Data Affected by Tracking Number
//	@Description	Retrieve all personal data categories affected in a complaint by its tracking number
//	@Tags			Complaints
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	path		string							true	"Tracking Number of the complaint"
//	@Success		200				{object}	GetPersonalDataAffectedResponse	"Personal data affected details"
//	@Failure		400				{object}	map[string]string				"Bad Request - Invalid tracking number"
//	@Failure		404				{object}	map[string]string				"Not Found - Complaint or personal data affected not found"
//	@Failure		500				{object}	map[string]string				"Internal server error"
//	@Router			/complaints/personal-data-affected [get]
func _() {}

// CreateComplaintAttachment godoc
//
//	@Summary		Add an attachment to a complaint
//	@Description	Adds a file attachment to a complaint using its tracking number
//	@Tags			Complaints
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateComplaintAttachmentRequest	true	"Attachment request"
//	@Success		200		{object}	string								"Attachment created"
//	@Failure		400		{object}	map[string]string					"Bad Request - validation error"
//	@Failure		404		{object}	map[string]string					"Complaint not found"
//	@Failure		500		{object}	map[string]string					"Internal server error"
//	@Router			/complaints/attachments [post]
func _() {}

// @Summary		Get Complaint Attachments
// @Description	Retrieve all attachments for a complaint using the tracking number
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			trackingNumber	query		string	true	"Tracking Number of the complaint"
// @Success		200				{object}	GetComplaintAttachmentsResponse
// @Failure		400				{object}	map[string]string	"Bad Request - Invalid tracking number"
// @Failure		404				{object}	map[string]string	"Complaint not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/complaints/attachments [get]
func _() {}

//	@Summary		Generate Complaint Letter
//	@Description	Generate a complaint letter PDF for a given tracking number.
//
// If the letter was already generated, it returns the existing file name.
//
//	@Tags			Complaints
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string				true	"Tracking Number of the complaint"
//	@Success		200				{string}	string				"Returns the generated complaint letter file name"
//	@Failure		400				{object}	map[string]string	"Bad Request - Invalid tracking number"
//	@Failure		404				{object}	map[string]string	"Complaint or person making the complaint not found"
//	@Failure		500				{object}	map[string]string	"Internal server error"
//	@Router			/complaints/preview-letter [get]
func _() {}

//	@Summary		Submit Application
//	@Description	Update the status of an application to "submitted" given its tracking number.
//
// This will only succeed if the application exists and is associated with a complaint.
//
//	@Tags			Complaints
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string							true	"Tracking Number of the application"
//	@Success		200				{object}	UpdateApplicationStatusResponse	"Returns the updated application tracking number and status"
//	@Failure		400				{object}	map[string]string				"Bad Request - Invalid tracking number or application not associated with a complaint"
//	@Failure		404				{object}	map[string]string				"Application not found"
//	@Failure		500				{object}	map[string]string				"Internal server error"
//	@Router			/complaints/submit [post]
func _() {}

// @Summary		List Complaints
// @Description	Retrieve a paginated list of complaints with optional filters such as tracking number, complaint name, application status, and organization name.
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			limit			query		int							false	"Page size, default 10"
// @Param			page			query		int							false	"Page number, starting from 1"
// @Param			trackingNumber	query		string						false	"Filter by exact tracking number"
// @Param			search			query		string						false	"Filter by first or last name of person making complaint"
// @Param			status			query		string						false	"Filter by application status"
// @Param			type			query		string						false	"Filter by organization name"
// @Success		200				{object}	ListComplaintsPagination	"Paginated list of complaints"
// @Failure		400				{object}	map[string]string			"Bad Request"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/complaints/list [get]
func _() {}

// @Summary		Approve Complaint
// @Description	Approves a complaint at the current workflow level.
// @Description	If approved by the Director, the system generates a COMPLAINT_DECISION document,
// @Description	updates the complaint record with the decision file,
// @Description	marks the application as approved, and sends a notification to the complainant.
// @Tags			Complaints
// @Accept			json
// @Produce		json
// @Param			request	body		ApproveComplaintRequest	true	"Approve Complaint Request"
// @Success		200		{object}	map[string]string		"Tracking number of the approved complaint"
// @Failure		400		{object}	map[string]string		"Validation error or bad request"
// @Failure		401		{object}	map[string]string		"Unauthorized user"
// @Failure		404		{object}	map[string]string		"Task or complaint not found"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/complaints/approve-complaint [post]
func _() {}
