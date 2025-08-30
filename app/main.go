package main

import (
	"data_parser/services/api"
	"data_parser/services/job"
	"data_parser/services/parser"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`

	Scraper struct {
		WorkerCount  int `mapstructure:"worker_count"`
		TimeoutSec   int `mapstructure:"timeout_sec"`
		MaxRetries   int `mapstructure:"max_retries"`
		RateLimitRPS int `mapstructure:"rate_limit_rps"`
	} `mapstructure:"scraper"`
}

func main() {
	cfg, err := loadNewConfig()

	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	rateLimiter := time.Tick(time.Second / time.Duration(cfg.Scraper.RateLimitRPS))

	jobManager := job.CreateNewManager()
	handler := api.CreateNewHandler(jobManager, parser.Config{
		TimeoutSec:  cfg.Scraper.TimeoutSec,
		MaxRetries:  cfg.Scraper.MaxRetries,
		RateLimiter: rateLimiter,
	})

	r := gin.Default()
	handler.RegisterRoutes(r)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server running on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func loadNewConfig() (Config, error) {
	var cfg Config
	viper.SetConfigFile("/Users/zorinmihail/Desktop/data_parser/config/config.yaml")

	if err := viper.ReadInConfig(); err != nil {
		return cfg, err
	}

	err := viper.Unmarshal(&cfg)
	return cfg, err
}
