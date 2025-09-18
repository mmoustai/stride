package server

import (
	"context"
	"errors"
	"net/http"
	"strings"

	auth "github.com/autopilot3/ap3-auth-go"
	"github.com/autopilot3/ap3-helpers-go/errorc"
	"github.com/autopilot3/ap3-helpers-go/http/route"
	"github.com/autopilot3/ap3-helpers-go/logger"
	"github.com/autopilot3/ap3-reference-api-go/server/contexts/root"
	"github.com/autopilot3/ap3-reference-api-go/server/handlers/something"
)

func (s *server) PublicHandle(w http.ResponseWriter, r *http.Request) (context.Context, error) {

	var rootCtx *root.Context
	rootCtx, ctx, err := root.CreateContext(w, r, s.config, s.services)
	if err != nil {
		if errors.Is(err, auth.ErrExpiredToken) {
			return ctx, errorc.NewHTTPError(ctx, http.StatusUnauthorized, err, logger.SetLevel(logger.LevelDebug))
		}
		if errors.Is(err, auth.ErrTokenMalformed) {
			return ctx, errorc.NewHTTPError(ctx, http.StatusUnauthorized, err, logger.SetLevel(logger.LevelDebug))
		}
		return ctx, errorc.NewHTTPError(ctx, http.StatusUnauthorized, err)
	}

	r = r.WithContext(ctx)
	switch {
	case strings.HasPrefix(r.URL.Path, "/something/"):
		return ctx, route.Handle(something.Router, r, root.GetPublicHandlerCaller(rootCtx, w, r))
	default:
		return ctx, errorc.UnknownMethod(r)
	}
}
