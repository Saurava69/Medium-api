package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"github.com/saurav/medium-api/internal/store"
)

type createKeyRequest struct {
	Name      string `json:"name" binding:"required"`
	ExpiresIn string `json:"expires_in,omitempty"`
}

func CreateKey(keyStore *store.KeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createKeyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error:   "invalid request body",
				Code:    http.StatusBadRequest,
				Details: "required field: name",
			})
			return
		}

		var expiresAt *time.Time
		if req.ExpiresIn != "" {
			duration, err := time.ParseDuration(req.ExpiresIn)
			if err != nil {
				c.JSON(http.StatusBadRequest, model.ErrorResponse{
					Error:   "invalid expires_in format",
					Code:    http.StatusBadRequest,
					Details: "use Go duration format: 24h, 720h, 8760h",
				})
				return
			}
			t := time.Now().Add(duration)
			expiresAt = &t
		}

		key, err := keyStore.CreateKey(req.Name, expiresAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{
				Error: "failed to create key",
				Code:  http.StatusInternalServerError,
			})
			return
		}

		c.JSON(http.StatusCreated, key)
	}
}

func ListKeys(keyStore *store.KeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		keys, err := keyStore.ListKeys()
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{
				Error: "failed to list keys",
				Code:  http.StatusInternalServerError,
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"keys": keys})
	}
}

func RevokeKey(keyStore *store.KeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid key ID",
				Code:  http.StatusBadRequest,
			})
			return
		}

		if err := keyStore.RevokeKey(id); err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{
				Error: "failed to revoke key",
				Code:  http.StatusInternalServerError,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "key revoked"})
	}
}

func DeleteKey(keyStore *store.KeyStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: "invalid key ID",
				Code:  http.StatusBadRequest,
			})
			return
		}

		if err := keyStore.DeleteKey(id); err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse{
				Error: "failed to delete key",
				Code:  http.StatusInternalServerError,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "key deleted"})
	}
}
