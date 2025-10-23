package news

// GetCategories godoc
//
//	@Summary		Get all news categories
//	@Description	Retrieve all categories with their article counts
//	@Tags			News
//	@Accept			json
//	@Produce		json
//	@Param			offset	query		int	false	"Page number"		minimum(1)
//	@Param			limit	query		int	false	"Items per page"	minimum(1)	maximum(100)
//	@Success		200		{array}		CategoryResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/news/categories [get]
func _() {}

// GetArticles godoc
//
//	@Summary		Get news articles
//	@Description	Retrieve paginated articles with filtering and search capabilities. Requires authentication.
//	@Tags			News
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			offset		query		int		false	"Page number"		minimum(1)
//	@Param			limit		query		int		false	"Items per page"	minimum(1)	maximum(100)
//	@Param			search		query		string	false	"Search term"
//	@Param			type		query		string	false	"Article type filter"	Enums(PDF,TEXT,SLIDES,VIDEO,CHECKLIST,TEMPLATE)
//	@Param			categoryId	query		string	false	"Category ID filter"
//	@Success		200			{object}	map[string]string
//	@Failure		400			{object}	map[string]string
//	@Failure		401			{object}	map[string]string
//	@Failure		500			{object}	map[string]string
//	@Router			/news/articles [get]
func _() {}

// GetPublicArticles godoc
//
//	@Summary		Get public news articles
//	@Description	Retrieve paginated public articles with filtering and search capabilities
//	@Tags			News
//	@Accept			json
//	@Produce		json
//	@Param			offset		query		int		false	"Page number"		minimum(1)
//	@Param			limit		query		int		false	"Items per page"	minimum(1)	maximum(100)
//	@Param			search		query		string	false	"Search term"
//	@Param			type		query		string	false	"Article type filter"	Enums(PDF,TEXT,SLIDES,VIDEO,CHECKLIST,TEMPLATE)
//	@Param			categoryId	query		string	false	"Category ID filter"
//	@Success		200			{object}	map[string]string
//	@Failure		400			{object}	map[string]string
//	@Failure		500			{object}	map[string]string
//	@Router			/news/articles/public [get]
func _() {}

// SaveCategory godoc
//
//	@Summary		Create or update a category
//	@Description	Create a new category or update an existing one
//	@Tags			News
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			request	body		CategoryRequest	true	"Category data"
//	@Success		200		{object}	CategoryResponse
//	@Success		201		{object}	CategoryResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/news/categories [post]
func _() {}

// SaveArticle godoc
//
//	@Summary		Create or update an article
//	@Description	Create a new article or update an existing one
//	@Tags			News
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			request	body		ArticleRequest	true	"Article data"
//	@Success		200		{object}	ArticleResponse
//	@Success		201		{object}	ArticleResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/news/articles [post]
func _() {}
