package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/framebuffers/alexandria/bcn"
)

type Services struct {
	BCN *bcn.Client
}

// New builds what the package's requests share. A missing or incomplete services file stops the
// application from starting.
func New(env *config.Env) (*Services, error) {
	operations, err := bcn.LoadServices(env.String("BCN_SERVICES_FILE", "bcn-services.json"))
	if err != nil {
		return nil, err
	}
	return &Services{BCN: bcn.NewClient(env.String("BCN_BASE_URL", ""), operations)}, nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
