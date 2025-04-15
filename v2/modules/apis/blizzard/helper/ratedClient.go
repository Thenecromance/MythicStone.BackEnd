package helper

import (
	"io"
	"net/http"

	"golang.org/x/time/rate"
)

type RatedClient struct {
	client  *http.Client
	limiter *rate.Limiter
}

// NewRatedClient initializes a RatedClient with a rate limit of 36,000 requests per hour.
func NewRatedClient() *RatedClient {
	return &RatedClient{
		client:  &http.Client{},
		limiter: rate.NewLimiter(rate.Every(1e9/10), 10), // 10 requests per second (36,000/hour)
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
