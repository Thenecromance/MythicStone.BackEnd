// Path: player_seracher
package player_seracherservice
import "context"

type Service struct {
}

func (s *Service) onStart(ctx context.Context) error {
	return nil
}
func (s *Service) onStop(ctx context.Context) error {
	return nil
}

func New() *Service {
	return &Service{}
}
