package media

type CollectionRequest struct {
	Id           string   `json:"id"`
	Name         string   `json:"name" validate:"required"`
	Caption      string   `json:"caption"`
	FeatureImage string   `json:"featureImage"`
	Files        []string `json:"files"`
}
