package breach

import _ "github.com/govnet-pdpo/pdpo-core-api/internal/app/attachments"

// @Summary		Create a Breach Notification
// @Description	Create a new breach notification. This will create a new application (or reuse one if tracking number is provided).
// @Description	If a registry ID is provided, organization details are autofilled. Otherwise, organization details must be manually provided.
// @Tags			Breaches
// @Accept			json
// @Produce		json
// @Param			request	body		CreateBreachRequest	true	"Breach notification request payload"
// @Success		200		{object}	BreachResponse		"Returns application tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request (validation error)"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/breaches [post]
func _() {}

// @Summary		Get Breach by Tracking Number
// @Description	Retrieve a breach record using its tracking number. Returns registry or organization details along with notifier personal info. The village is returned as villageId only.
// @Tags			Breaches
// @Accept			json
// @Produce		json
// @Param			trackingNumber	query		string				true	"Application tracking number"
// @Success		200				{object}	BreachResponse		"Returns breach notification details including registry/organization and notifier info"
// @Failure		400				{object}	map[string]string	"Invalid request (validation error)"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		404				{object}	map[string]string	"Breach not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/breaches [get]
func _() {}

// SaveBreachDetailsAndSubjects godoc
//
//	@Summary		Save Breach Details and Subjects
//	@Description	Saves the breach details, data subjects, and personal data affected for a given tracking number.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			request	body		BreachDetailsAndSubjectsRequest	true	"Breach details and subjects payload"
//	@Success		200		{string}	string							"Returns tracking number of saved breach"
//	@Failure		400		{object}	map[string]string				"Validation error"
//	@Failure		401		{object}	map[string]string				"Unauthorized"
//	@Failure		404		{object}	map[string]string				"Breach not found"
//	@Failure		500		{object}	map[string]string				"Internal server error"
//	@Router			/breaches/details [post]
func _() {}

// GetBreachDetailsAndSubjects godoc
//
//	@Summary		Get Breach Details and Subjects
//	@Description	Retrieve the breach details, data subjects, and personal data affected for a given tracking number.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string								true	"Application tracking number"
//	@Success		200				{object}	GetBreachDetailsAndSubjectsResponse	"Returns breach details including data subjects and personal data affected"
//	@Failure		400				{object}	map[string]string					"Validation error"
//	@Failure		401				{object}	map[string]string					"Unauthorized"
//	@Failure		404				{object}	map[string]string					"Breach not found"
//	@Failure		500				{object}	map[string]string					"Internal server error"
//	@Router			/breaches/details [get]
func _() {}

// SaveContainmentAndRecovery godoc
//
//	@Summary		Save Containment and Recovery Information
//	@Description	Records or updates the measures taken before, during, and after a breach to contain and recover data.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ContainmentRecoveryRequest	true	"Containment and Recovery request payload"
//	@Success		200		{object}	map[string]interface{}		"Returns the tracking number of the saved breach record"
//	@Failure		400		{object}	map[string]string			"Validation error"
//	@Failure		401		{object}	map[string]string			"Unauthorized"
//	@Failure		404		{object}	map[string]string			"Breach not found"
//	@Failure		500		{object}	map[string]string			"Internal server error"
//	@Router			/breaches/recovery [post]
func _() {}

// GetContainmentAndRecovery godoc
//
//	@Summary		Get Containment and Recovery Details
//	@Description	Retrieves the recorded containment and recovery measures for a given breach tracking number.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string						true	"Breach tracking number"
//	@Success		200				{object}	ContainmentRecoveryResponse	"Returns containment and recovery information for the given tracking number"
//	@Failure		400				{object}	map[string]string			"Validation error"
//	@Failure		401				{object}	map[string]string			"Unauthorized"
//	@Failure		404				{object}	map[string]string			"Record not found"
//	@Failure		500				{object}	map[string]string			"Internal server error"
//	@Router			/breaches/recovery [get]
func _() {}

// GetConsequenceScales godoc
//
//	@Summary		Get Breach Consequence Scales
//	@Description	Retrieves all predefined breach consequence scales (NEGLIGIBLE, LIMITED, SIGNIFICANT, MAXIMUM) with their descriptions.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		ConsequenceScaleResponse	"Returns a list of breach consequence scales"
//	@Failure		400	{object}	map[string]string			"Validation error"
//	@Failure		401	{object}	map[string]string			"Unauthorized"
//	@Failure		500	{object}	map[string]string			"Internal server error"
//	@Router			/breaches/consequence-scales [get]
func _() {}

// SaveBreachConsequence godoc
//
//	@Summary		Save Breach Consequence
//	@Description	Saves a consequence for a breach identified by tracking number. Requires consequence type and scale.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		BreachConsequenceRequest	true	"Breach consequence payload"
//	@Success		200		{string}	string						"Returns the breach tracking number"
//	@Failure		400		{object}	map[string]string			"Validation error"
//	@Failure		401		{object}	map[string]string			"Unauthorized"
//	@Failure		404		{object}	map[string]string			"Breach not found"
//	@Failure		500		{object}	map[string]string			"Internal server error"
//	@Router			/breaches/consequences [post]
func _() {}

// GetBreachConsequences godoc
//
//	@Summary		Get Breach Consequences
//	@Description	Retrieves all recorded consequences for a breach by tracking number, including consequence type and scale details.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string						true	"Breach tracking number"
//	@Success		200				{array}		BreachConsequenceResponse	"Returns a list of breach consequences of type and scale details"
//	@Failure		400				{object}	map[string]string			"Validation error"
//	@Failure		401				{object}	map[string]string			"Unauthorized"
//	@Failure		404				{object}	map[string]string			"Breach not found"
//	@Failure		500				{object}	map[string]string			"Internal server error"
//	@Router			/breaches/consequences [get]
func _() {}

// SaveBreachPotentialHarms godoc
//
//	@Summary		Save Breach Potential Harms
//	@Description	Saves selected potential harms for a breach, along with the submitter's first and last name.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		BreachPotentialHarmsRequest	true	"Selected harms and submitter info"
//	@Success		200		{string}	string						"Returns the breach tracking number"
//	@Failure		400		{object}	map[string]string			"Validation error"
//	@Failure		401		{object}	map[string]string			"Unauthorized"
//	@Failure		404		{object}	map[string]string			"Breach not found"
//	@Failure		500		{object}	map[string]string			"Internal server error"
//	@Router			/breaches/harm [post]
func _() {}

// GetBreachPotentialHarms godoc
//
//	@Summary		Get Breach Potential Harms
//	@Description	Retrieves all potential harms selected for a breach by tracking number, including submitter info.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string						true	"Breach tracking number"
//	@Success		200				{array}		BreachPotentialHarmResponse	"Returns a list of potential harms with submitter info"
//	@Failure		400				{object}	map[string]string			"Validation error"
//	@Failure		401				{object}	map[string]string			"Unauthorized"
//	@Failure		404				{object}	map[string]string			"Breach not found"
//	@Failure		500				{object}	map[string]string			"Internal server error"
//	@Router			/breaches/harm [get]
func _() {}

// CreateBreachAttachment godoc
//
//	@Summary		Create or update a breach attachment
//	@Description	Creates a new attachment for a breach identified by tracking number, or updates the file if the key already exists.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		attachments.AttachmentRequest	true	"Attachment data including tracking number, key, and file name"
//	@Success		200		{object}	attachments.AttachmentResponse	"Returns the tracking number of the breach"
//	@Failure		400		{object}	map[string]string				"Validation error"
//	@Failure		401		{object}	map[string]string				"Unauthorized"
//	@Failure		404		{object}	map[string]string				"Breach not found"
//	@Failure		500		{object}	map[string]string				"Internal server error"
//	@Router			/breaches/attachments [post]
func _() {}

// GetBreachAttachmentsByTrackingNumber godoc
//
//	@Summary		Get breach attachments
//	@Description	Retrieves all attachments for a breach identified by tracking number.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Param			trackingNumber	query		string							true	"Breach tracking number"
//	@Success		200				{array}	attachments.AttachmentResponse	"Returns a list of breach attachments"
//	@Failure		400				{object}	map[string]string				"Validation error"
//	@Failure		401				{object}	map[string]string				"Unauthorized"
//	@Failure		404				{object}	map[string]string				"Breach not found"
//	@Failure		500				{object}	map[string]string				"Internal server error"
//	@Router			/breaches/attachments [get]
func _() {}

// GetPotentialHarms godoc
//
//	@Summary		List Potential Harms
//	@Description	Retrieves all predefined potential harms with their descriptions.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		PotentialHarmResponse	"Returns a list of potential harms"
//	@Failure		400	{object}	map[string]string		"Validation error"
//	@Failure		401	{object}	map[string]string		"Unauthorized"
//	@Failure		500	{object}	map[string]string		"Internal server error"
//	@Router			/breaches/harm-list [get]
func _() {}

// GetBreachConsequenceTypes godoc
//
//	@Summary		List Breach Consequence Types
//	@Description	Retrieves all predefined breach consequence types with their descriptions.
//	@Tags			Breaches
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		BreachConsequenceTypeResponse	"Returns a list of breach consequence types"
//	@Failure		400	{object}	map[string]string				"Validation error"
//	@Failure		401	{object}	map[string]string				"Unauthorized"
//	@Failure		500	{object}	map[string]string				"Internal server error"
//	@Router			/breaches/consequences-type-list [get]
func _() {}
