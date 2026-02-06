package media

type CollectionRequest struct {
	Id      string   `json:"id"`
	Name    string   `json:"name" validate:"required"`
	Caption string   `json:"caption"`
	Files   []string `json:"files"`
}
