//go:build integration

package repository

import (
	"testing"

	"github.com/quollix/common/assert"
	"github.com/quollix/common/quollix/api"
)

func TestRedirectRepository_CRUD(t *testing.T) {
	InitDeps()
	redirect := api.RedirectDto{SourceDomain: "redirect-source.example.test", TargetDomain: "anywhere.example.org"}
	defer RedirectRepo.DeleteRedirect(redirect.SourceDomain)

	assert.Nil(t, RedirectRepo.AddRedirect(redirect))
	duplicateRedirect := api.RedirectDto{SourceDomain: redirect.SourceDomain, TargetDomain: "other.example.org"}
	assert.NotNil(t, RedirectRepo.AddRedirect(duplicateRedirect))

	redirects, err := RedirectRepo.ListRedirects()
	assert.Nil(t, err)
	assert.Equal(t, []api.RedirectDto{redirect}, redirects)

	assert.Nil(t, RedirectRepo.DeleteRedirect(redirect.SourceDomain))
	redirects, err = RedirectRepo.ListRedirects()
	assert.Nil(t, err)
	assert.Equal(t, 0, len(redirects))
}
