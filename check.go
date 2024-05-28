package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type options struct {
	Redis *redis.Client
}

type IncomingRequest struct {
	HashedMsisdn string `json:"hashed_msisdn,omitempty"`
}

type HashedMsisdnResponse struct {
	Msisdn string `json:"msisdn,omitempty"`
}

func getMsisdn(opt *options) gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			ctx = c.Request.Context()
			req IncomingRequest
			err error
		)

		// Marshal request
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "invalid json"})
			return
		}

		// Check redis
		val, err := opt.Redis.Get(ctx, req.HashedMsisdn).Result()
		switch {
		case err == nil:
			c.JSON(http.StatusOK, &HashedMsisdnResponse{Msisdn: val})
		case errors.Is(err, redis.Nil):
			c.JSON(http.StatusNotFound, gin.H{"message": "msisdn not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to retrieve msisdn"})
		}
	}
}
