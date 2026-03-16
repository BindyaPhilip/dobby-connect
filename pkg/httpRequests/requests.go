package httpRequests

type PagedRequest struct {
	Limit           int32       `json:"limit"`
	Page            int32       `json:"page"`
	StartDate       string      `json:"startDate"`
	EndDate         string      `json:"endDate"`
	Status          string      `json:"status"`
	ApplicationType string      `json:"applicationType"`
	UserType        string      `json:"userType"`
	TrackingNumber  string      `json:"trackingNumber"`
	Search          string      `json:"search"`
	Type            string      `json:"type"`
	RegistryID      interface{} `json:"registryID"`
	Query           interface{} `json:"query"`
	ParentId        string      `json:"parentId"`
	CategoryId      string      `json:"categoryId"`
	UserId          string      `json:"userId"`
	ApplicationID   string      `json:"applicationID"`
	SortColumn      string      `json:"sortColumn"`
	SortOrder       string      `json:"sortOrder"`
}

type Pagination struct {
	Limit      int   `json:"limit,omitempty;query:limit"`
	Page       int   `json:"page,omitempty;query:page"`
	TotalRows  int64 `json:"totalRows"`
	TotalPages int   `json:"totalPages"`
	Rows       any   `json:"rows"`
}
