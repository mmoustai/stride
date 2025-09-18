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

func (s *server) InternalHandle(w http.ResponseWriter, r *http.Request) (context.Context, error) {
	var rootCtx *root.InternalContext
	rootCtx, ctx, err := root.CreateInternalContext(w, r, s.config, s.services)
	if err != nil {
		return ctx, err
	}

	r = r.WithContext(ctx)
	switch {
	case strings.HasPrefix(r.URL.Path, "/int/something/"):
		// use sub-router for more sophisticated endpoint handling (more than one endpoint match this pattern /int/something/:subpath)
		return ctx, route.Handle(something.InternalRouter, r, root.GetInternalHandlerCaller(rootCtx, w, r))
	default:
		return ctx, errorc.UnknownMethod(r)
	}
}
