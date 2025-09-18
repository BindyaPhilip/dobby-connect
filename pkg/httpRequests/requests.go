package httpRequests

type PagedRequest struct {
	Limit          int32  `json:"limit"`
	Page           int32  `json:"page"`
	StartDate      string `json:"startDate"`
	EndDate        string `json:"endDate"`
	Status         string `json:"status"`
	TrackingNumber string `json:"trackingNumber"`
	Search         string `json:"search"`
}

type Pagination struct {
	Limit      int   `json:"limit,omitempty;query:limit"`
	Page       int   `json:"page,omitempty;query:page"`
	TotalRows  int64 `json:"total_rows"`
	TotalPages int   `json:"total_pages"`
	ParamTotal int64 `json:"params_total"`
	Rows       any   `json:"rows"`
}
