package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/saurav/medium-api/internal/cache"
	"github.com/saurav/medium-api/internal/fetcher"
	"github.com/saurav/medium-api/internal/model"
)

type MediumService struct {
	rss   *fetcher.RSS
	cache *cache.Cache
}

func New(rss *fetcher.RSS, c *cache.Cache) *MediumService {
	return &MediumService{
		rss:   rss,
		cache: c,
	}
}

func (s *MediumService) GetArticle(ctx context.Context, id string) (*model.Article, error) {
	key := "article:" + id
	if cached, ok := s.cache.Get(key); ok {
		return cached.(*model.Article), nil
	}

	username := extractUsernameFromID(id)
	if username == "" {
		return nil, fmt.Errorf("username required: use format @username/article-slug-id")
	}

	articles, err := s.rss.FetchUserArticles(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("fetching user feed: %w", err)
	}

	for i := range articles {
		if matchesArticleID(articles[i], id) {
			s.cache.SetWithTTL(key, &articles[i], 15*time.Minute)
			return &articles[i], nil
		}
	}

	return nil, fmt.Errorf("article not found in user's recent feed")
}

func (s *MediumService) GetUserArticles(ctx context.Context, username string) (*model.ArticleListResponse, error) {
	key := "user:" + username
	if cached, ok := s.cache.Get(key); ok {
		return cached.(*model.ArticleListResponse), nil
	}

	articles, err := s.rss.FetchUserArticles(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("fetching user articles: %w", err)
	}

	metas := make([]model.ArticleMeta, 0, len(articles))
	for _, a := range articles {
		metas = append(metas, a.ToMeta())
	}

	resp := &model.ArticleListResponse{
		Articles: metas,
	}

	s.cache.SetWithTTL(key, resp, 5*time.Minute)
	return resp, nil
}

func (s *MediumService) GetTagArticles(ctx context.Context, tag string) (*model.ArticleListResponse, error) {
	key := "tag:" + tag
	if cached, ok := s.cache.Get(key); ok {
		return cached.(*model.ArticleListResponse), nil
	}

	articles, err := s.rss.FetchTagArticles(ctx, tag)
	if err != nil {
		return nil, fmt.Errorf("fetching tag articles: %w", err)
	}

	metas := make([]model.ArticleMeta, 0, len(articles))
	for _, a := range articles {
		metas = append(metas, a.ToMeta())
	}

	resp := &model.ArticleListResponse{
		Articles: metas,
	}

	s.cache.SetWithTTL(key, resp, 5*time.Minute)
	return resp, nil
}

func (s *MediumService) SearchArticles(ctx context.Context, query string) (*model.ArticleListResponse, error) {
	key := "search:" + query
	if cached, ok := s.cache.Get(key); ok {
		return cached.(*model.ArticleListResponse), nil
	}

	tag := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(query)), " ", "-")
	articles, err := s.rss.FetchTagArticles(ctx, tag)
	if err != nil {
		return nil, fmt.Errorf("searching articles: %w", err)
	}

	metas := make([]model.ArticleMeta, 0, len(articles))
	for _, a := range articles {
		metas = append(metas, a.ToMeta())
	}

	resp := &model.ArticleListResponse{
		Articles: metas,
	}

	s.cache.SetWithTTL(key, resp, 3*time.Minute)
	return resp, nil
}

func extractUsernameFromID(id string) string {
	if strings.HasPrefix(id, "@") {
		parts := strings.SplitN(id[1:], "/", 2)
		return parts[0]
	}
	return ""
}

func matchesArticleID(article model.Article, id string) bool {
	parts := strings.Split(id, "/")
	slug := parts[len(parts)-1]
	return strings.Contains(article.URL, slug) || strings.Contains(article.ID, slug)
}
