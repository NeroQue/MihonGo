package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/engine"
)

// EngineState is the result of the startup probe. A missing or down engine is
// a state, not an error: the reader still opens, and the settings screen says
// what is missing.
type EngineState struct {
	Client  *engine.Client
	Status  engine.Status
	Message string
}

// StartEngine builds the client from configuration and asks the engine for its
// sources. It never returns an error, so a missing engine cannot stop startup.
func StartEngine(ctx context.Context, cfg config.Config, hc *http.Client) EngineState {
	addr := strings.TrimSpace(cfg.EngineURL)
	if addr == "" {
		return EngineState{Message: "engine: no address set, extensions are off"}
	}
	client, err := engine.New(addr, hc)
	if err != nil {
		return EngineState{Message: fmt.Sprintf("engine: bad address %q: %v", addr, err)}
	}
	status := engine.Probe{Client: client}.Check(ctx)
	if !status.Reachable {
		return EngineState{
			Client:  client,
			Status:  status,
			Message: fmt.Sprintf("engine: unreachable at %s: %s", status.URL, status.Err),
		}
	}
	return EngineState{
		Client:  client,
		Status:  status,
		Message: fmt.Sprintf("engine: ok at %s, %d source", status.URL, len(status.Sources)),
	}
}

// Line is the stable one-line form, with no address and no clock.
func (s EngineState) Line() string {
	return fmt.Sprintf("engine: %s, %d source", s.Status.Word(), len(s.Status.Sources))
}
