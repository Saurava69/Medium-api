package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/service"
)

func SearchArticles(svc *service.MediumService) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "query parameter 'q' is required",
				Code:  http.StatusBadRequest,
			})
			return
		}

		resp, err := svc.SearchArticles(c.Request.Context(), query)
		if err != nil {
			c.JSON(http.StatusBadGateway, model.ErrorResponse{
				Error:   "failed to search articles",
				Code:    http.StatusBadGateway,
				Details: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
