package Interface

import "context"

// Authenticator is an interface for Oauth authentication.
type Authenticator interface {
	//SetClient(ID string, Secret string)

	Authorize(ctx context.Context) (bool, error)
	Refresh(ctx context.Context) (bool, error)
	Invalidate(ctx context.Context) (bool, error)
	GetAccessToken(ctx context.Context) (string, error)
}
