// Path: period
package periodservice

import "context"

type Service struct {
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func (s *Service) Period() {

}

func New() *Service {
	return &Service{}
}
