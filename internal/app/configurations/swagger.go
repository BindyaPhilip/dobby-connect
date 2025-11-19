package configurations

// Configurations API Swagger Documentation

// @Summary		Get Classifications
// @Description	Get list of classifications with optional parent filtering
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			parentId	query		string					false	"Parent classification ID for filtering"
// @Param			search		query		string					false	"Search term"
// @Param			status		query		string					false	"Status filter"
// @Success		200			{array}		ClassificationResponse	"List of classifications"
// @Failure		400			{object}	map[string]string		"Invalid request"
// @Failure		500			{object}	map[string]string		"Internal server error"
// @Router			/configurations/classifications [get]
func _() {}

// @Summary		Create or Update Classification
// @Description	Create a new classification or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		ClassificationsRequest	true	"Classification data"
// @Success		200		{object}	ClassificationResponse	"Created/updated classification"
// @Failure		400		{object}	map[string]string		"Invalid request (e.g., self-parenting)"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/configurations/classifications [post]
func _() {}

// @Summary		Get Regulators
// @Description	Get list of regulatory bodies
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string				false	"Search term"
// @Param			status	query		string				false	"Status filter"
// @Success		200		{array}		RegulatorResponse	"List of regulators"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/regulators [get]
func _() {}

// @Summary		Create or Update Regulator
// @Description	Create a new regulator or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		RegulatorRequest	true	"Regulator data"
// @Success		200		{object}	RegulatorResponse	"Created/updated regulator"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/regulators [post]
func _() {}

// @Summary		Get Nature of Business List
// @Description	Get list of nature of business types
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string						false	"Search term"
// @Param			status	query		string						false	"Status filter"
// @Success		200		{array}		NatureOfBusinessResponse	"List of nature of business types"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/configurations/nature-of-business [get]
func _() {}

// @Summary		Create or Update Nature of Business
// @Description	Create a new nature of business type or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		NatureOfBusinessRequest		true	"Nature of business data"
// @Success		200		{object}	NatureOfBusinessResponse	"Created/updated nature of business"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/configurations/nature-of-business [post]
func _() {}

// @Summary		Get DPO Titles
// @Description	Get list of Data Protection Officer titles
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string				false	"Search term"
// @Param			status	query		string				false	"Status filter"
// @Success		200		{array}		DpoTitleResponse	"List of DPO titles"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/dpo-titles [get]
func _() {}

// @Summary		Create or Update DPO Title
// @Description	Create a new DPO title or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		DpoTitleRequest		true	"DPO title data"
// @Success		200		{object}	DpoTitleResponse	"Created/updated DPO title"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/dpo-titles [post]
func _() {}

// @Summary		Get Professional Qualifications
// @Description	Get list of professional qualifications
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string								false	"Search term"
// @Param			status	query		string								false	"Status filter"
// @Success		200		{array}		ProfessionalQualificationResponse	"List of professional qualifications"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/professional-qualifications [get]
func _() {}

// @Summary		Create or Update Professional Qualification
// @Description	Create a new professional qualification or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		ProfessionalQualificationRequest	true	"Professional qualification data"
// @Success		200		{object}	ProfessionalQualificationResponse	"Created/updated professional qualification"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/professional-qualifications [post]
func _() {}

// @Summary		Get Professional Certifications
// @Description	Get list of professional certifications
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string								false	"Search term"
// @Param			status	query		string								false	"Status filter"
// @Success		200		{array}		ProfessionalCertificationResponse	"List of professional certifications"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/professional-certifications [get]
func _() {}

// @Summary		Create or Update Professional Certification
// @Description	Create a new professional certification or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		ProfessionalCertificationRequest	true	"Professional certification data"
// @Success		200		{object}	ProfessionalCertificationResponse	"Created/updated professional certification"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/professional-certifications [post]
func _() {}

// @Summary		Get Professional Memberships
// @Description	Get list of professional memberships
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string							false	"Search term"
// @Param			status	query		string							false	"Status filter"
// @Success		200		{array}		ProfessionalMembershipResponse	"List of professional memberships"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/professional-membership [get]
func _() {}

// @Summary		Create or Update Professional Membership
// @Description	Create a new professional membership or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		ProfessionalMembershipRequest	true	"Professional membership data"
// @Success		200		{object}	ProfessionalMembershipResponse	"Created/updated professional membership"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/professional-membership [post]
func _() {}

// @Summary		Get Data to be Collected Types
// @Description	Get list of data types that can be collected
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string						false	"Search term"
// @Param			scope	query		string						false	"Scope filter (e.g.,PERSONAL,CHILDREN,SECURITY_MEASURES,)"
// @Param			status	query		string						false	"Status filter"
// @Param			type	query		string						false	"User type filter (e.g., multiple,single)"
// @Success		200		{array}		DataToBeCollectedResponse	"List of data collection types"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/configurations/data-to-be-collected [get]
func _() {}

// @Summary		Create Data Collection Type
// @Description	Create a new data collection type
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		DataToBeCollectedRequest	true	"Data collection type data"
// @Success		200		{object}	DataToBeCollectedResponse	"Created data collection type"
// @Failure		500		{object}	map[string]string			"Internal server error"
// @Router			/configurations/data-to-be-collected [post]
func _() {}

// @Summary		Get Data Disclosure Bodies
// @Description	Get list of data disclosure bodies/persons
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string								false	"Search term"
// @Param			status	query		string								false	"Status filter"
// @Success		200		{array}		DataDisclosurePersonBodyResponse	"List of data disclosure bodies"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/data-disclosure-bodies [get]
func _() {}

// @Summary		Create or Update Data Disclosure Body
// @Description	Create a new data disclosure body or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		DataDisclosurePersonBodyRequest		true	"Data disclosure body data"
// @Success		200		{object}	DataDisclosurePersonBodyResponse	"Created/updated data disclosure body"
// @Failure		500		{object}	map[string]string					"Internal server error"
// @Router			/configurations/data-disclosure-bodies [post]
func _() {}

// @Summary		Get Data Disclosure Purposes
// @Description	Get list of data disclosure purposes
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string							false	"Search term"
// @Param			status	query		string							false	"Status filter"
// @Success		200		{array}		DataDisclosurePurposeResponse	"List of data disclosure purposes"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/data-disclosure-purposes [get]
func _() {}

// @Summary		Create or Update Data Disclosure Purpose
// @Description	Create a new data disclosure purpose or update an existing one
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		DataDisclosurePurposeRequest	true	"Data disclosure purpose data"
// @Success		200		{object}	DataDisclosurePurposeResponse	"Created/updated data disclosure purpose"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/data-disclosure-purposes [post]
func _() {}

// @Summary		Get Laws for Data Collection
// @Description	Get list of laws governing data collection
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string							false	"Search term"
// @Param			status	query		string							false	"Status filter"
// @Success		200		{array}		LawsForDataCollectionResponse	"List of data collection laws"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/laws-for-data-collection [get]
func _() {}

// @Summary		Get Breach types
// @Description	Get list of breach types
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			search	query		string				false	"Search term"
// @Param			status	query		string				false	"Status filter"
// @Success		200		{array}		BreachTypeResponse	"List of breach types"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/breach-types [get]
func _() {}

// @Summary		Create Law for Data Collection
// @Description	Create a new law for data collection
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		LawsForDataCollectionRequest	true	"Law for data collection data"
// @Success		200		{object}	LawsForDataCollectionResponse	"Created law for data collection"
// @Failure		500		{object}	map[string]string				"Internal server error"
// @Router			/configurations/laws-for-data-collection [post]
func _() {}

// @Summary		Create Breach Type
// @Description	Create a breach type
// @Tags			Configurations
// @Accept			json
// @Produce		json
// @Param			request	body		BreachTypeRequest	true	"Law for data collection data"
// @Success		200		{object}	BreachTypeResponse	"Created law for data collection"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/configurations/breach-types [post]
func _() {}
