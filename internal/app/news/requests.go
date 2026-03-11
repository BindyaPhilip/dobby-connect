package news

import "time"


type CategoryRequest struct {
	Id   string `json:"id"`
	Name string `json:"name" validate:"required"`
	Icon string `json:"icon"`
}

type ArticleRequest struct {
	Id               string `json:"id"`
	FeaturedImage    string `json:"featuredImage"`
	AuthorName       string `json:"authorName"`
	Title            string `json:"title" validate:"required"`
	CategoryID       string `json:"categoryId" validate:"required"`
	ShortDescription string `json:"shortDescription" validate:"required"`
	Body             string `json:"body" validate:"required"`
	IsPublished      bool   `json:"isPublished"`
	PublishedAt      *time.Time `json:"publishedAt"`
}

type ArticlePagedRequest struct {
	Limit       int32  `json:"limit"`
	Page        int32  `json:"page"`
	Search      string `json:"search"`
	Type        string `json:"type"`
	CategoryId  string `json:"categoryId"`
	IsPublished *bool   `json:"isPublished"`
}

type ArticlePublicationRequest struct {
	Id string `json:"id" validate:"required"`
	IsPublished bool `json:"isPublished" validate:"required"`
}