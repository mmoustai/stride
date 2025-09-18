package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/autopilot3/ap3-helpers-go/errorc"
	"github.com/autopilot3/ap3-helpers-go/http/route"
	"github.com/autopilot3/ap3-reference-api-go/server/contexts/root"
	"github.com/autopilot3/ap3-reference-api-go/server/handlers/something"
)

func (s *server) NoauthHandle(w http.ResponseWriter, r *http.Request) (context.Context, error) {
	const maxReqBodySize = int64(200) * 1024
	r.Body = http.MaxBytesReader(w, r.Body, maxReqBodySize)

	var rootCtx *root.NoauthContext
	rootCtx, ctx, err := root.CreateNoauthContext(w, r, s.config, s.services)
	if err != nil {
		return ctx, errorc.NewHTTPError(ctx, http.StatusUnauthorized, err)
	}

	r = r.WithContext(ctx)
	switch {
	case strings.HasPrefix(r.URL.Path, "/-/something/"):
		return ctx, route.Handle(something.NoauthRouter, r, root.GetNoauthHandlerCaller(rootCtx, w, r))
	default:
		return ctx, errorc.UnknownMethod(r)
	}
}
