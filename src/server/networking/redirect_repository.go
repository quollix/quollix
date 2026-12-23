package networking

import (
	"server/tools"

	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type RedirectRepository interface {
	AddRedirect(redirect api.RedirectDto) error
	ListRedirects() ([]api.RedirectDto, error)
	DeleteRedirect(sourceDomain string) error
}

type RedirectRepositoryImpl struct {
	DbConnector tools.DatabaseConnector
}

const SourceDomainAlreadyExistsError = "source domain already exists"

func (r *RedirectRepositoryImpl) AddRedirect(redirect api.RedirectDto) error {
	result, err := r.DbConnector.GetDB().Exec(`
INSERT INTO redirects (source_domain, target_domain)
VALUES ($1, $2)
ON CONFLICT (source_domain) DO NOTHING
`, redirect.SourceDomain, redirect.TargetDomain)
	if err != nil {
		return u.Logger.NewError(err.Error())
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return u.Logger.NewError(err.Error())
	}
	if rowsAffected == 0 {
		return u.Logger.NewError(SourceDomainAlreadyExistsError)
	}
	return nil
}

func (r *RedirectRepositoryImpl) ListRedirects() ([]api.RedirectDto, error) {
	rows, err := r.DbConnector.GetDB().Query(`
SELECT source_domain, target_domain
FROM redirects
ORDER BY source_domain
`)
	if err != nil {
		return nil, u.Logger.NewError(err.Error())
	}
	defer u.Close(rows)

	redirects := make([]api.RedirectDto, 0)
	for rows.Next() {
		var redirect api.RedirectDto
		if err := rows.Scan(&redirect.SourceDomain, &redirect.TargetDomain); err != nil {
			return nil, u.Logger.NewError(err.Error())
		}
		redirects = append(redirects, redirect)
	}
	if err := rows.Err(); err != nil {
		return nil, u.Logger.NewError(err.Error())
	}
	return redirects, nil
}

func (r *RedirectRepositoryImpl) DeleteRedirect(sourceDomain string) error {
	_, err := r.DbConnector.GetDB().Exec(`DELETE FROM redirects WHERE source_domain = $1`, sourceDomain)
	if err != nil {
		return u.Logger.NewError(err.Error())
	}
	return nil
}
