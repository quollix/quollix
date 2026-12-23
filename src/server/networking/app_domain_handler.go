package networking

import (
	"net/http"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
	"github.com/quollix/common/validation"
)

type AppDomainHandler struct {
	AppDomainService AppDomainService
}

func (h *AppDomainHandler) List(w http.ResponseWriter, _ *http.Request) {
	appDomains, err := h.AppDomainService.ListAppDomains()
	if err != nil {
		u.WriteResponseError(w, nil, err)
		return
	}

	u.SendJsonResponse(w, appDomains)
}

func (h *AppDomainHandler) Add(w http.ResponseWriter, r *http.Request) {
	request, ok := validation.ReadBody[api.AppDomainDto](w, r)
	if !ok {
		return
	}

	err := h.AppDomainService.AddAppDomain(*request)
	if err != nil {
		u.WriteResponseError(w, u.MapOf(SourceDomainAlreadyExistsError, ReservedSourceDomainError), err)
	}
}

func (h *AppDomainHandler) Delete(w http.ResponseWriter, r *http.Request) {
	request, ok := validation.ReadBody[api.AppDomainDeleteRequest](w, r)
	if !ok {
		return
	}

	err := h.AppDomainService.DeleteAppDomain(request.SourceDomain)
	if err != nil {
		u.WriteResponseError(w, nil, err)
	}
}
