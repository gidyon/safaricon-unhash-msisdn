package main

import (
	"flag"
	"net/http"

	"github.com/gidyon/gomicro/utils/errs"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

var (
	configFile = flag.String("config-file", ".env", "Configuration file")
)

func main() {
	flag.Parse()

	// Config in .env
	viper.SetConfigFile(*configFile)

	viper.AutomaticEnv()

	// Read config from .env
	err := viper.ReadInConfig()
	errs.Panic(err)

	// Open redis connection
	redisDB := redis.NewClient(&redis.Options{
		Network:         viper.GetString("REDIS_NETWORK"),
		Addr:            viper.GetString("REDIS_ADDRESS"),
		Username:        viper.GetString("REDIS_USERNAME"),
		Password:        viper.GetString("REDIS_PASSWORD"),
		DB:              viper.GetInt("REDIS_DBNAME"),
		MaxRetries:      viper.GetInt("REDIS_MAX_RETRIES"),
		ReadTimeout:     viper.GetDuration("REDIS_READ_TIMEOUT"),
		WriteTimeout:    viper.GetDuration("REDIS_WRITE_TIMEOUT"),
		MinIdleConns:    viper.GetInt("REDIS_MIN_IDLE_CONNS"),
		ConnMaxLifetime: viper.GetDuration("REDIS_MAX_CONN_AGE"),
	})

	router := gin.Default()

	// Cors handler
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Accept",
			"Access-Control-Allow-Origin",
			"Authorization",
			"Cache-Control",
			"Content-Type",
			"DNT",
			"If-Modified-Since",
			"Keep-Alive",
			"Origin",
			"User-Agent",
			"X-Requested-With",
		},
		ExposeHeaders:             []string{"Authorization"},
		MaxAge:                    1728,
		AllowCredentials:          true,
		OptionsResponseStatusCode: 200,
	}))

	// Handle all unrouted requests and redirect to "/"
	router.NoRoute(func(c *gin.Context) {
		c.Redirect(http.StatusPermanentRedirect, "/")
	})

	opt := &options{
		Redis: redisDB,
	}

	// Get msidn from hash
	router.POST("/api/getMsisdn", getMsisdn(opt))

	errs.Panic(router.Run(":" + viper.GetString("HTTP_PORT")))
}
