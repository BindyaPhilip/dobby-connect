package information_centers

// GetCategories godoc
//
//	@Summary		Get all information center categories
//	@Description	Retrieve all categories with their resource counts
//	@Tags			Information Center
//	@Accept			json
//	@Produce		json
//	@Param			offset	query		int	false	"Page number"		minimum(1)
//	@Param			limit	query		int	false	"Items per page"	minimum(1)	maximum(100)
//	@Success		200		{array}		CategoryResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/information_center/categories [get]
func _() {}

// GetResources godoc
//
//	@Summary		Get information center resources
//	@Description	Retrieve paginated resources with filtering and search capabilities. Requires authentication.
//	@Tags			Information Center
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			offset		query		int		false	"Page number"		minimum(1)
//	@Param			limit		query		int		false	"Items per page"	minimum(1)	maximum(100)
//	@Param			search		query		string	false	"Search term"
//	@Param			type		query		string	false	"Resource type filter"	Enums(PDF,TEXT,SLIDES,VIDEO,CHECKLIST,TEMPLATE)
//	@Param			categoryId	query		string	false	"Category ID filter"
//	@Success		200			{object}	map[string]string
//	@Failure		400			{object}	map[string]string
//	@Failure		401			{object}	map[string]string
//	@Failure		500			{object}	map[string]string
//	@Router			/information_center/resources [get]
func _() {}

// GetPublicResources godoc
//
//	@Summary		Get public information center resources
//	@Description	Retrieve paginated public resources with filtering and search capabilities
//	@Tags			Information Center
//	@Accept			json
//	@Produce		json
//	@Param			offset		query		int		false	"Page number"		minimum(1)
//	@Param			limit		query		int		false	"Items per page"	minimum(1)	maximum(100)
//	@Param			search		query		string	false	"Search term"
//	@Param			type		query		string	false	"Resource type filter"	Enums(PDF,TEXT,SLIDES,VIDEO,CHECKLIST,TEMPLATE)
//	@Param			categoryId	query		string	false	"Category ID filter"
//	@Success		200			{object}	map[string]string
//	@Failure		400			{object}	map[string]string
//	@Failure		500			{object}	map[string]string
//	@Router			/information_center/resources/public [get]
func _() {}

// SaveCategory godoc
//
//	@Summary		Create or update a category
//	@Description	Create a new category or update an existing one
//	@Tags			Information Center
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			request	body		CategoryRequest	true	"Category data"
//	@Success		200		{object}	CategoryResponse
//	@Success		201		{object}	CategoryResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/information_center/categories [post]
func _() {}

// SaveResource godoc
//
//	@Summary		Create or update a resource
//	@Description	Create a new resource or update an existing one
//	@Tags			Information Center
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			request	body		ResourceRequest	true	"Resource data"
//	@Success		200		{object}	ResourceResponse
//	@Success		201		{object}	ResourceResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/information_center/resources [post]
func _() {}
