package httpRequests

type PagedRequest struct {
	Limit            int32 `json:"limit"`
	Page             int32 `json:"page"`
	Query            any   `json:"query"`
	ID               any   `json:"id"`
	Reference        any   `json:"reference"`
	SiteID           any   `json:"siteId"`
	ActivityID       any   `json:"activityId"`
	StartDate        any   `json:"startDate"`
	EndDate          any   `json:"endDate"`
	Status           any   `json:"status"`
	Name             any   `json:"name"`
	TrackingNumber   any   `json:"trackingNumber"`
	Email            any   `json:"email"`
	Brn              any   `json:"brn"`
	UtbLicenseNumber any   `json:"utbLicenseNumber"`
	Params           any   `json:"params"`
}

type Pagination struct {
	Limit      int   `json:"limit,omitempty;query:limit"`
	Page       int   `json:"page,omitempty;query:page"`
	TotalRows  int64 `json:"total_rows"`
	TotalPages int   `json:"total_pages"`
	ParamTotal int64 `json:"params_total"`
	Rows       any   `json:"rows"`
}
