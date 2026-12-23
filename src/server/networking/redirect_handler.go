package networking

import (
	"net/http"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
	"github.com/quollix/common/validation"
)

type RedirectHandler struct {
	RedirectService RedirectService
}

func (h *RedirectHandler) List(w http.ResponseWriter, _ *http.Request) {
	redirects, err := h.RedirectService.ListRedirects()
	if err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}

	u.SendJsonResponse(w, redirects)
}

func (h *RedirectHandler) Add(w http.ResponseWriter, r *http.Request) {
	request, ok := validation.ReadBody[api.RedirectDto](w, r)
	if !ok {
		return
	}

	err := h.RedirectService.AddRedirect(*request)
	if err != nil {
		u.WriteResponseError(w, u.MapOf(SourceDomainAlreadyExistsError, ReservedSourceDomainError, SelfRedirectError), err)
	}
}

func (h *RedirectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	request, ok := validation.ReadBody[api.RedirectDeleteRequest](w, r)
	if !ok {
		return
	}

	err := h.RedirectService.DeleteRedirect(request.SourceDomain)
	if err != nil {
		u.WriteResponseError(w, nil, err)
	}
}
