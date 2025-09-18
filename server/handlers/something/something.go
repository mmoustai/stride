package something

import (
	"context"
	"net/http"
	"time"

	"github.com/autopilot3/ap3-helpers-go/errorc"
	"github.com/autopilot3/ap3-reference-api-go/server/contexts/root"
)

func handleGetSomething(rootCtx *root.InternalContext, w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte(`{"fake-get": true}`))
	return err
}

func handlePostSomething(rootCtx *root.InternalContext, w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte(`{"fake-post-something": true}`))
	return err
}

// NOTE: handlePostSomethingMore handler use public context as is used by both internal and public endpoint
func handlePostSomethingMore(rootCtx *root.Context, w http.ResponseWriter, r *http.Request) error {
	_, err := w.Write([]byte(`{"fake-post-something-more": true}`))
	return err
}

// NOTE: handleSomethingCallback uses noauth context
func handleSomethingCallback(rootCtx *root.NoauthContext, w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Minute)
	defer cancel()
	err := rootCtx.Services.Something.Boo(ctx, r.URL.Query().Get("err") != "")
	if err != nil {
		return errorc.DefaultHandleError(ctx, r, err)
	}
	http.Redirect(w, r, "https://example.com?fake=true", http.StatusFound)
	return nil
}
