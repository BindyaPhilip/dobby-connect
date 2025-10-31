package registration

// @Summary		Save Entity/Organization Details
// @Description	Save or update entity/organization registration details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		EntityRegistrationRequest	true	"Entity registration data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/entity-details [post]
func _() {}

// @Summary		Save Individual Details
// @Description	Save or update individual registration details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		IndividualRegistrationRequest	true	"Individual registration data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/registration/individual-details [post]
func _() {}

// @Summary		Save DPO Details
// @Description	Save or update Data Protection Officer details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DpoDetailsRequest	true	"DPO details data"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/registration/dpo-details [post]
func _() {}

// @Summary		Save Data Categories
// @Description	Save data categories to be collected
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DataCategoryRequest	true	"Data categories data"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/registration/data-categories [post]
func _() {}

// @Summary		Save Children Data Collection
// @Description	Save children data collection details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DataCategoryRequest	true	"Children data collection data"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/registration/children-data [post]
func _() {}

// @Summary		Save Data Collection Purpose
// @Description	Save data collection purpose and retention details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DataCollectionPurposeRequest	true	"Data collection purpose data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/registration/data-collection-purpose [post]
func _() {}

// @Summary		Save Data Disclosure
// @Description	Save data disclosure and transfer details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DataDisclosureTransferRequest	true	"Data disclosure data"
// @Success		200		{object}	map[string]string				"Returns tracking number"
// @Failure		400		{object}	map[string]string				"Invalid request"
// @Failure		401		{object}	map[string]string				"Unauthorized"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/registration/data-disclosure [post]
func _() {}

// @Summary		Save Security Measures
// @Description	Save security measures implementation details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SecurityMeasuresRequest	true	"Security measures data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/registration/security-measures [post]
func _() {}

// @Summary		Save Attachments
// @Description	Save registration attachments and documents
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		AttachmentUploadRequest	true	"Attachments data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/registration/attachments [post]
func _() {}

// @Summary		Save Declaration Details
// @Description	Save or update declaration details
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		DeclarationRequest	true	"Declaration Data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/declaration [post]
func _() {}

// @Summary		Submit Application
// @Description	Submit registration application for review
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		SubmitApplicationRequest	true	"Submission data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/submit [post]
func _() {}

// @Summary		Legal Approve Application
// @Description	Legal team approval of registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ApproveApplicationRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/approve-legal [post]
func _() {}

// @Summary		Technical Approve Application
// @Description	Technical team approval of registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ApproveApplicationRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/approve-technical [post]
func _() {}

// @Summary		Director Approve Application
// @Description	Director approval of registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		ApproveApplicationRequest	true	"Approval data"
// @Success		200		{object}	map[string]string			"Returns tracking number"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/approve-director [post]
func _() {}

// @Summary		Retry Account Creation
// @Description	Retry user account creation for registration
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		RetryAccountCreationRequest	true	"Retry account data"
// @Success		200		{object}	map[string]string			"Account creation result"
// @Failure		400		{object}	map[string]string			"Invalid request"
// @Failure		401		{object}	map[string]string			"Unauthorized"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/registration/retry-account [post]
func _() {}

// @Summary		Query Director Application
// @Description	Director queries on registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		QueryApplicationRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/registration/query-director [post]
func _() {}

// @Summary		Query Legal Application
// @Description	Legal team queries on registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		QueryApplicationRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/registration/query-legal [post]
func _() {}

// @Summary		Query Technical Application
// @Description	Technical team queries on registration application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			request	body		QueryApplicationRequest	true	"Query data"
// @Success		200		{object}	map[string]string		"Returns tracking number"
// @Failure		400		{object}	map[string]string		"Invalid request"
// @Failure		401		{object}	map[string]string		"Unauthorized"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/registration/query-technical [post]
func _() {}

// @Summary		Get All Registrations
// @Description	Get paginated list of all registrations (Admin)
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int					false	"Page number"		default(1)
// @Param			limit		query		int					false	"Items per page"	default(15)
// @Param			search		query		string				false	"Search term"
// @Param			status		query		string				false	"Status filter"
// @Param			type		query		string				false	"Type filter (INDIVIDUAL/ENTITY)"
// @Param			startDate	query		string				false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string				false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	map[string]string	"Paginated registration list"
// @Failure		401			{object}	map[string]string	"Unauthorized"
// @Failure		500			{object}	map[string]string	"Internal server error"
// @Router			/registration [get]
func _() {}

// @Summary		Get User Registrations
// @Description	Get paginated list of registrations for current user
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			page		query		int					false	"Page number"		default(1)
// @Param			limit		query		int					false	"Items per page"	default(15)
// @Param			search		query		string				false	"Search term"
// @Param			status		query		string				false	"Status filter"
// @Param			type		query		string				false	"Type filter (INDIVIDUAL/ENTITY)"
// @Param			startDate	query		string				false	"Start date (YYYY-MM-DD)"
// @Param			endDate		query		string				false	"End date (YYYY-MM-DD)"
// @Success		200			{object}	map[string]string	"Paginated registration list"
// @Failure		401			{object}	map[string]string	"Unauthorized"
// @Failure		500			{object}	map[string]string	"Internal server error"
// @Router			/registration/user [get]
func _() {}

// @Summary		Get Registration Details
// @Description	Get complete registration details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	RegistrationResponse	"Registration details"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Registration not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/registration/details [get]
func _() {}

// @Summary		Get Entity Details
// @Description	Get entity/organization details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	EntityRegistrationResponse	"Entity details"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Entity details not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/registration/entity-details [get]
func _() {}

// @Summary		Get Individual Details
// @Description	Get individual details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	IndividualRegistrationResponse	"Individual details"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Individual details not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/registration/individual-details [get]
func _() {}

// @Summary		Get DPO Details
// @Description	Get Data Protection Officer details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string				true	"Tracking number"
// @Success		200				{object}	DpoDetailsResponse	"DPO details"
// @Failure		400				{object}	map[string]string	"Invalid tracking number"
// @Failure		401				{object}	map[string]string	"Unauthorized"
// @Failure		404				{object}	map[string]string	"DPO details not found"
// @Failure		500				{object}	map[string]string	"Internal server error"
// @Router			/registration/dpo-details [get]
func _() {}

// @Summary		Get Data Categories
// @Description	Get data categories by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	DataCategoryResponse	"Data categories"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Data categories not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/registration/data-categories [get]
func _() {}

// @Summary		Get Children Data
// @Description	Get children data collection details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string					true	"Tracking number"
// @Success		200				{object}	DataCategoryResponse	"Children data collection"
// @Failure		400				{object}	map[string]string		"Invalid tracking number"
// @Failure		401				{object}	map[string]string		"Unauthorized"
// @Failure		404				{object}	map[string]string		"Children data not found"
// @Failure		500				{object}	map[string]string		"Internal server error"
// @Router			/registration/children-data [get]
func _() {}

// @Summary		Get Data Collection Purpose
// @Description	Get data collection purpose details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	DataCollectionPurposeResponse	"Data collection purpose"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Data collection purpose not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/registration/data-collection-purpose [get]
func _() {}

// @Summary		Get Data Disclosure
// @Description	Get data disclosure details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	DataDisclosureTransferResponse	"Data disclosure details"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Data disclosure not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/registration/data-disclosure [get]
func _() {}

// @Summary		Get Registration declaration
// @Description	Get registration declaration by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string							true	"Tracking number"
// @Success		200				{object}	DeclarationResponse	"Declaration"
// @Failure		400				{object}	map[string]string				"Invalid tracking number"
// @Failure		401				{object}	map[string]string				"Unauthorized"
// @Failure		404				{object}	map[string]string				"Data disclosure not found"
// @Failure		500				{object}	map[string]string				"Internal server error"
// @Router			/registration/declaration [get]
func _() {}

// @Summary		Get Security Measures
// @Description	Get security measures details by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	SecurityMeasuresResponse	"Security measures"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Security measures not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/registration/security-measures [get]
func _() {}

// @Summary		Get Attachments
// @Description	Get registration attachments by tracking number
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			trackingNumber	query		string						true	"Tracking number"
// @Success		200				{object}	AttachmentUploadResponse	"Registration attachments"
// @Failure		400				{object}	map[string]string			"Invalid tracking number"
// @Failure		401				{object}	map[string]string			"Unauthorized"
// @Failure		404				{object}	map[string]string			"Attachments not found"
// @Failure		500				{object}	map[string]string			"Internal server error"
// @Router			/registration/attachments [get]
func _() {}

// @Summary		Get Query Responses
// @Description	Get all query responses for an application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			query	path		string				true	"Application ID"
// @Success		200		{array}		QueryResponse		"List of query responses"
// @Failure		400		{object}	map[string]string	"Invalid application ID"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/registration/queries/{query} [get]
func _() {}

// @Summary		Get Latest Query Response
// @Description	Get the latest query response for an application
// @Tags			Registration
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Param			query	path		string				true	"Application ID"
// @Success		200		{object}	QueryResponse		"Latest query response"
// @Failure		400		{object}	map[string]string	"Invalid application ID"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/registration/queries/latest/{query} [get]
func _() {}
