package something

import (
	"context"
	"fmt"

	"github.com/autopilot3/ap3-helpers-go/logger"
	"github.com/autopilot3/ap3-reference-api-go/config"
	gtypes "github.com/autopilot3/ap3-types-go/types"
)

const SomeCollection = "some"

type Service struct {
	Config *config.Config
}

func Create(conf *config.Config) *Service {
	service := &Service{
		Config: conf,
	}
	return service
}

func (s *Service) Boo(ctx context.Context, returnErr bool) error {
	logger.Infow(ctx, "Boo Boo", "Boo", "someservice")
	if returnErr {
		return s.internalFunc(ctx)
	}
	return nil
}

func (s *Service) internalFunc(_ context.Context) error {
	return gtypes.NewErrorStack(fmt.Errorf("Some internal error"))
}
