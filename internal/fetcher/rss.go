package fetcher

import (
	"context"
	"crypto/md5"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/saurav/medium-api/internal/model"
)

type RSS struct {
	client *http.Client
	parser *gofeed.Parser
}

func NewRSS(client *http.Client) *RSS {
	return &RSS{
		client: client,
		parser: gofeed.NewParser(),
	}
}

func (r *RSS) FetchUserArticles(ctx context.Context, username string) ([]model.Article, error) {
	url := fmt.Sprintf("https://medium.com/feed/@%s", username)
	return r.fetchFeed(ctx, url, username)
}

func (r *RSS) FetchTagArticles(ctx context.Context, tag string) ([]model.Article, error) {
	url := fmt.Sprintf("https://medium.com/feed/tag/%s", tag)
	return r.fetchFeed(ctx, url, "")
}

func (r *RSS) fetchFeed(ctx context.Context, url string, defaultUsername string) ([]model.Article, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MediumAPI/1.0)")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching feed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed returned status %d", resp.StatusCode)
	}

	feed, err := r.parser.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing feed: %w", err)
	}

	articles := make([]model.Article, 0, len(feed.Items))
	for _, item := range feed.Items {
		article := r.itemToArticle(item, defaultUsername)
		articles = append(articles, article)
	}

	return articles, nil
}

func (r *RSS) itemToArticle(item *gofeed.Item, defaultUsername string) model.Article {
	var publishedAt time.Time
	if item.PublishedParsed != nil {
		publishedAt = *item.PublishedParsed
	}

	username := defaultUsername
	authorName := ""
	if item.Author != nil {
		authorName = item.Author.Name
		if username == "" {
			username = extractUsername(item.Link)
		}
	}

	tags := make([]string, 0, len(item.Categories))
	tags = append(tags, item.Categories...)

	id := item.GUID
	if id == "" {
		id = generateID(item.Link)
	}

	imageURL := ""
	if item.Image != nil {
		imageURL = item.Image.URL
	}

	return model.Article{
		ID:          id,
		Title:       item.Title,
		Content:     item.Content,
		Author:      model.Author{Username: username, Name: authorName},
		PublishedAt: publishedAt,
		Tags:        tags,
		URL:         item.Link,
		ImageURL:    imageURL,
	}
}

func extractUsername(url string) string {
	parts := strings.Split(url, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, "@") {
			return strings.TrimPrefix(part, "@")
		}
	}
	return ""
}

func generateID(s string) string {
	hash := md5.Sum([]byte(s))
	return fmt.Sprintf("%x", hash[:8])
}
