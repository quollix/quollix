package alerts

import (
	"net/http"
)

type DevelopmentAlertHandler struct {
	State *DevelopmentStateRepository
}

func (h *DevelopmentAlertHandler) ToggleFiringAlert(w http.ResponseWriter, _ *http.Request) {
	h.State.ToggleFiringAlert()
}
