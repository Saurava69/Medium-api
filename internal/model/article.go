package model

import "time"

type Article struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Author      Author    `json:"author"`
	Content     string    `json:"content"`
	PublishedAt time.Time `json:"published_at"`
	Tags        []string  `json:"tags"`
	URL         string    `json:"url"`
	ImageURL    string    `json:"image_url,omitempty"`
}

type ArticleMeta struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Author      Author    `json:"author"`
	PublishedAt time.Time `json:"published_at"`
	Tags        []string  `json:"tags"`
	URL         string    `json:"url"`
	ImageURL    string    `json:"image_url,omitempty"`
}

type Author struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

type ArticleListResponse struct {
	Articles []ArticleMeta `json:"articles"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

func (a *Article) ToMeta() ArticleMeta {
	return ArticleMeta{
		ID:          a.ID,
		Title:       a.Title,
		Author:      a.Author,
		PublishedAt: a.PublishedAt,
		Tags:        a.Tags,
		URL:         a.URL,
		ImageURL:    a.ImageURL,
	}
}
