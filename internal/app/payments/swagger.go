package payments

import _ "github.com/govnet-pdpo/pdpo-core-api/pkg/httpRequests"

// @Summary		Generate PRN
// @Description	Generate a Payment Reference Number (PRN) for payment
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			request	body		PRNRequest				true	"PRN data"
// @Success		200		{object}	external.PrnResponse	"PRN generated successfully"
// @Failure		400		{object}	map[string]string		"Invalid request parameters"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments/prn/generate [post]
func _() {}

// @Summary		Make Payment
// @Description	Initiate a payment transaction
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			request	body		PaymentRequest		true	"Payment request data"
// @Success		200		{object}	PaymentResponse		"Payment initiated successfully"
// @Failure		400		{object}	map[string]string	"Invalid request or validation error"
// @Failure		500		{object}	map[string]string	"Internal server error"
// @Router			/payments/make [post]
func _() {}

// @Summary		Cancel Payment
// @Description	Cancel a pending or initiated payment by transaction ID
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			request	body		CancelPaymentRequest	true	"Cancellation request data"
// @Success		200		{object}	CancelPaymentResponse	"Payment cancelled successfully"
// @Failure		400		{object}	map[string]string		"Invalid request or validation error"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments/cancel [post]
func _() {}

// @Summary		Get Payment by Transaction ID
// @Description	Retrieve payment details by transaction ID
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			query	path		string					true	"Transaction ID"
// @Success		200		{object}	map[string]interface{}	"Payment details"
// @Failure		404		{object}	map[string]string		"Payment not found"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments/status/{query} [get]
func _() {}

// @Summary		Get Payment PRN Details
// @Description	Check the status and details of a PRN
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			query	path		string					true	"PRN number"
// @Success		200		{object}	external.PrnResponse	"PRN status details"
// @Failure		404		{object}	map[string]string		"PRN not found"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments/prn/check/{query} [get]
func _() {}

// @Summary		List Payments
// @Description	Get paginated list of all payments
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			page	query		int						false	"Page number"		default(1)
// @Param			limit	query		int						false	"Items per page"	default(15)
// @Success		200		{object}	httpRequests.Pagination	"Paginated payment list"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments [get]
func _() {}

// @Summary		Get Payment by Application ID
// @Description	Retrieve payment details by application ID (UUID)
// @Tags			Payments
// @Accept			json
// @Produce		json
// @Param			query	path		string					true	"Application ID (UUID)"
// @Success		200		{object}	map[string]interface{}	"Payment details"
// @Failure		404		{object}	map[string]string		"Payment not found"
// @Failure		500		{object}	map[string]string		"Internal server error"
// @Router			/payments/application/{query} [get]
func _() {}
