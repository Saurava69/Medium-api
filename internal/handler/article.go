package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/service"
)

func GetArticle(svc *service.MediumService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "article ID is required. Use format: @username/article-slug-id",
				Code:  http.StatusBadRequest,
			})
			return
		}

		article, err := svc.GetArticle(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, model.ErrorResponse{
				Error:   "article not found",
				Code:    http.StatusNotFound,
				Details: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, article)
	}
}
