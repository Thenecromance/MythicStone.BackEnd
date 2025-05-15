package helper

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type RatedClient struct {
	client  *http.Client
	limiter *rate.Limiter
}

// NewRatedClient initializes a RatedClient with a rate limit of 36,000 requests per hour.
func NewRatedClient() *RatedClient {
	r := &RatedClient{
		client: &http.Client{
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
			},
		},
		limiter: rate.NewLimiter(rate.Every(time.Second/20), 10), // 10 requests per second (36,000/hour)
	}

	return r

}

func (rc *RatedClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	// Wait for permission from the rate limiter.
	if err := rc.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	// Perform the HTTP request.
	resp, err := rc.client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil

}
