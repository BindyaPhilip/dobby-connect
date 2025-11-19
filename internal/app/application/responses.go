package application

type ApplicationStatisticsResponse struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

type ApplicationStatusStatisticsResponse struct {
	Type   string `json:"type"`
	Status string `json:"status"`
	Count  int64  `json:"count"`
}
