package apidocs

import (
	"net/http"

	"github.com/rs/zerolog/log"

	_ "embed"
)

//go:embed spec/swagger.json
var specJSON []byte

func (h *Handler) serveSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(specJSON); err != nil {
		log.Error().Err(err).Msg("apidocs: failed to write spec")
	}
}
