package endpoints

import (
	"net/http"

	"github.com/go-chi/chi"
)

func (h *Handler) CampaignStart(w http.ResponseWriter, r *http.Request) (any, int, error) {
	id := chi.URLParam(r, "id")
	err := h.CampaignService.Start(id)
	return nil, 200, err
}
