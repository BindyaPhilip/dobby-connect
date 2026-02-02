package dashboard

import _ "github.com/govnet-pdpo/pdpo-core-api/internal/store/sql/db"

// Dashboard API Swagger Documentation

// @Summary		Get Review Progress Breakdown
// @Description	Get breakdown of application review progress
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetReviewProgressBreakdownRow	"Review progress breakdown"
// @Failure		500	{object}	map[string]string					"Internal server error"
// @Router			/dashboard/review-progress [get]
func _() {}

// @Summary		Get Application KPIs
// @Description	Get key performance indicators for applications
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetApplicationKpiRow	"Application KPIs"
// @Failure		500	{object}	map[string]string		"Internal server error"
// @Router			/dashboard/application-kpis [get]
func _() {}

// @Summary		Get Applications by Status
// @Description	Get applications grouped by their current status
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetApplicationByStatusRow	"Applications by status"
// @Failure		500	{object}	map[string]string				"Internal server error"
// @Router			/dashboard/application-by-status [get]
func _() {}

// @Summary		Get Service Trends
// @Description	Get trends analysis for services over time
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetServiceTrendsRow	"Service trends"
// @Failure		500	{object}	map[string]string		"Internal server error"
// @Router			/dashboard/service-trends [get]
func _() {}

// @Summary		Get Queried Applications by Type
// @Description	Get applications with queries grouped by query type
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetQueriedApplicationsByTypeRow	"Queried applications by type"
// @Failure		500	{object}	map[string]string					"Internal server error"
// @Router			/dashboard/queried-applications [get]
func _() {}

// @Summary		Get Certificate Statistics
// @Description	Get statistics about certificates/licenses
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{object}	db.GetCertificateStatsRow	"Certificate statistics"
// @Failure		500	{object}	map[string]string			"Internal server error"
// @Router			/dashboard/certificate-stats [get]
func _() {}

// @Summary		Get Revenue by Service
// @Description	Get revenue breakdown by service type
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetRevenueByServiceRow	"Revenue by service"
// @Failure		500	{object}	map[string]string			"Internal server error"
// @Router			/dashboard/revenue-by-service [get]
func _() {}

// @Summary		Get Review Progress Breakdown
// @Description	Get detailed breakdown of review progress
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetReviewProgressBreakdownRow	"Review progress breakdown"
// @Failure		500	{object}	map[string]string					"Internal server error"
// @Router			/dashboard/review-progress-breakdown [get]
func _() {}

// @Summary		Get Application Age Analysis
// @Description	Get analysis of application ages/durations
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetApplicationAgeAnalysisRow	"Application age analysis"
// @Failure		500	{object}	map[string]string				"Internal server error"
// @Router			/dashboard/application-age-analysis [get]
func _() {}

// @Summary		Get Certificates Expiring Soon
// @Description	Get list of certificates that are expiring soon
// @Tags			Dashboard
// @Accept			json
// @Produce		json
// @Success		200	{array}		db.GetCertificatesExpiringSoonRow	"Certificates expiring soon"
// @Failure		500	{object}	map[string]string					"Internal server error"
// @Router			/dashboard/certificates-expiring-soon [get]
func _() {}
