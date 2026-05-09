package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/service"
)

func GetUserArticles(svc *service.MediumService) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		if username == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "username is required",
				Code:  http.StatusBadRequest,
			})
			return
		}

		resp, err := svc.GetUserArticles(c.Request.Context(), username)
		if err != nil {
			c.JSON(http.StatusBadGateway, model.ErrorResponse{
				Error:   "failed to fetch articles",
				Code:    http.StatusBadGateway,
				Details: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, resp)
	}
}
