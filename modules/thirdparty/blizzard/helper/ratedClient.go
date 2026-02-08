package helper

import (
	"io"
	"net/http"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/time/rate"
)

type RatedClient struct {
	client  *http.Client
	limiter *rate.Limiter
}

func init() {
	viper.SetDefault("api.blizzard.rate_limit", 36000) // Default rate limit of 36,000 requests per hour
}

// NewRatedClient initializes a RatedClient with a rate limit of 36,000 requests per hour.
func NewRatedClient() *RatedClient {
	requestsPerHour := viper.GetInt("api.blizzard.rate_limit")
	interval := time.Hour / time.Duration(requestsPerHour) // 100ms
	return &RatedClient{
		client:  &http.Client{},
		limiter: rate.NewLimiter(rate.Every(interval), 10), // 10 requests per second (36,000/hour)
	}
}

func (rc *RatedClient) Do(req *http.Request) ([]byte, error) {
	// Wait for permission from the rate limiter.
	if err := rc.limiter.Wait(req.Context()); err != nil {
		return nil, err
	}

	// Perform the HTTP request.
	resp, err := rc.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read and return the response body.
	return io.ReadAll(resp.Body)

}
