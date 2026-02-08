package helper

import (
	"MythicStone/modules/system/logger"
	"context"
	"net/http"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/time/rate"
)

type RatedClient struct {
	client  *http.Client
	limiter *rate.Limiter
	agent   string
}

func init() {
	viper.SetDefault("api.cn.user-agent", "")    // Enable or disable the CN API
	viper.SetDefault("api.cn.rate_limit", 36000) // Default rate limit of 36,000 requests per hour
}

// NewRatedClient initializes a RatedClient with a rate limit of 36,000 requests per hour.
func NewRatedClient() *RatedClient {
	requestsPerHour := viper.GetInt("api.cn.rate_limit")
	interval := time.Hour / time.Duration(requestsPerHour) // 100ms

	return &RatedClient{
		client:  &http.Client{},
		limiter: rate.NewLimiter(rate.Every(interval), 10), // 10 requests per second (36,000/hour)
		agent:   viper.GetString("api.cn.user-agent"),
	}

}

func (rc *RatedClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	// Wait for permission from the rate limiter.
	if err := rc.limiter.Wait(ctx); err != nil {
		logger.GetLoggerByName("RatedClient").Errorf("Rate limit exceeded: %v", err)
		return nil, err
	}
	logger.GetLoggerByName("RatedClient").Debugf("making request to %s", req.URL.String())
	req.Header.Set("User-Agent", rc.agent)
	// Perform the HTTP request.

	return rc.client.Do(req)
}
