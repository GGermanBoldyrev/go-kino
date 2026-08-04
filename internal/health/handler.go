package health

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/pkg/cache/redis"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
)

type Handler struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func NewHandler(db *pgxpool.Pool, rdb *redis.Client) *Handler {
	return &Handler{db: db, redis: rdb}
}

type dependencyStatus struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type response struct {
	Status       string             `json:"status"`
	Timestamp    time.Time          `json:"timestamp"`
	Dependencies []dependencyStatus `json:"dependencies"`
}

type ResponseEnvelope struct {
	Success bool     `json:"success" example:"true"`
	Data    response `json:"data"`
}

// @Summary		Health check
// @Description	Readiness probe: pings hard dependencies (postgres). Responds 200 either way; the body status is "ok" or "degraded".
// @Tags			health
// @Produce		json
// @Success		200	{object}	ResponseEnvelope
// @Router			/health [get]
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	deps := []dependencyStatus{
		checkDependency(ctx, "postgres", h.db.Ping),
		checkDependency(ctx, "redis", h.redis.Ping),
	}

	status := "ok"
	for _, d := range deps {
		if d.Status != "ok" {
			status = "degraded"
		}
	}

	respond.OK(w, response{
		Status:       status,
		Timestamp:    time.Now().UTC(),
		Dependencies: deps,
	})
}

func checkDependency(ctx context.Context, name string, ping func(context.Context) error) dependencyStatus {
	if err := ping(ctx); err != nil {
		return dependencyStatus{Name: name, Status: "error: " + err.Error()}
	}
	return dependencyStatus{Name: name, Status: "ok"}
}
