package accounts

// @Summary		Save Account
// @Description	Create a user account
// @Tags			Accounts
// @Accept			json
// @Produce		json
// @Param			request	body		AccountRequest		true	"Account data"
// @Success		200		{object}	map[string]string	"Returns tracking number"
// @Failure		400		{object}	map[string]string	"Invalid request"
// @Failure		401		{object}	map[string]string	"Unauthorized"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/accounts [post]
func _() {}

// @Summary		Get User Accounts
// @Description	Create a user account
// @Tags			Accounts
// @Accept			json
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	AccountResponse		"Returns tracking number"
// @Failure		400	{object}	map[string]string	"Invalid request"
// @Failure		401	{object}	map[string]string	"Unauthorized"
// @Failure		500	{object}	map[string]string	"Internal server error"
// @Router			/accounts [get]
func _() {}
