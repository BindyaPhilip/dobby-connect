package news

import (
	"github.com/google/uuid"
)

type CategoryResponse struct {
	Id            uuid.UUID `json:"id"`
	Name          string    `json:"name"`
	ArticlesCount int64     `json:"articlesCount"`
}

type ArticleResponse struct {
	Id               uuid.UUID `json:"id"`
	FeaturedImage    string    `json:"featuredImage"`
	Title            string    `json:"title" validate:"required"`
	AuthorName       string    `json:"authorName"`
	CategoryID       uuid.UUID `json:"categoryId"`
	ShortDescription string    `json:"shortDescription"`
	Body             string    `json:"body"`
	IsPublished      bool      `json:"isPublished"`
	PublishedAt      string    `json:"publishedAt"`
	CreatedAt        string    `json:"createdAt"`
	UpdatedAt        string    `json:"updatedAt"`
}
