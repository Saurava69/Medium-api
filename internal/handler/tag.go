package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/service"
)

func GetTagArticles(svc *service.MediumService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tag := c.Param("tag")
		if tag == "" {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "tag is required",
				Code:  http.StatusBadRequest,
			})
			return
		}

		resp, err := svc.GetTagArticles(c.Request.Context(), tag)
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
