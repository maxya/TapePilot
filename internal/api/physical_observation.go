package api

import (
	"errors"
	"net/http"
	"os"

	"github.com/maxya/TapePilot/internal/physicalobs"
	"github.com/maxya/TapePilot/internal/store"
)

// RegisterPhysicalObservation belongs exclusively to the authenticated machine
// listener. The endpoint reads a local publication and performs no device I/O.
func RegisterPhysicalObservation(mux *http.ServeMux, stateDir string) {
	route(mux, "GET /api/v1/physical/last-observation", http.StatusOK,
		func(_ http.ResponseWriter, r *http.Request) (any, error) {
			o, err := physicalobs.Read(stateDir)
			if errors.Is(err, os.ErrNotExist) {
				return nil, store.ErrNotFound
			}
			return o, err
		})
}
