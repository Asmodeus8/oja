package app

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Asmodeus8/oja/server/internal/httpx"
	"github.com/Asmodeus8/oja/server/internal/seed"
	"github.com/jackc/pgx/v5/pgxpool"
)

type demoReset struct {
	pool    *pgxpool.Pool
	token   string
	handler func() http.Handler
	running atomic.Bool
	wait    bool
}

func (d *demoReset) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(got), []byte(d.token)) != 1 {
		httpx.Fail(w, r, httpx.Unauthorized())
		return
	}
	if !d.running.CompareAndSwap(false, true) {
		httpx.Fail(w, r, httpx.Conflict("A reset is already running"))
		return
	}
	run := func() error {
		defer d.running.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		start := time.Now()
		err := seed.Reset(ctx, d.pool, d.handler())
		if err != nil {
			slog.Error("demo reset failed", "err", err)
		} else {
			slog.Info("demo reset", "ms", time.Since(start).Milliseconds())
		}
		return err
	}
	if d.wait {
		if err := run(); err != nil {
			httpx.Fail(w, r, err)
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"reset": "done"})
		return
	}
	go run()
	httpx.JSON(w, http.StatusAccepted, map[string]any{"reset": "started"})
}
