package networking

import (
	"server/tools"

	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type AppDomainRepository interface {
	AddAppDomain(appDomain api.AppDomainDto) error
	ListAppDomains() ([]api.AppDomainDto, error)
	DeleteAppDomain(sourceDomain string) error
}

type AppDomainRepositoryImpl struct {
	DbConnector tools.DatabaseConnector
}

func (r *AppDomainRepositoryImpl) AddAppDomain(appDomain api.AppDomainDto) error {
	result, err := r.DbConnector.GetDB().Exec(`
INSERT INTO app_domains (source_domain, container_name)
VALUES ($1, $2)
ON CONFLICT (source_domain) DO NOTHING
`, appDomain.SourceDomain, appDomain.ContainerName)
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

func (r *AppDomainRepositoryImpl) ListAppDomains() ([]api.AppDomainDto, error) {
	rows, err := r.DbConnector.GetDB().Query(`
SELECT source_domain, container_name
FROM app_domains
ORDER BY source_domain
`)
	if err != nil {
		return nil, u.Logger.NewError(err.Error())
	}
	defer u.Close(rows)

	appDomains := make([]api.AppDomainDto, 0)
	for rows.Next() {
		var appDomain api.AppDomainDto
		if err := rows.Scan(&appDomain.SourceDomain, &appDomain.ContainerName); err != nil {
			return nil, u.Logger.NewError(err.Error())
		}
		appDomains = append(appDomains, appDomain)
	}
	if err := rows.Err(); err != nil {
		return nil, u.Logger.NewError(err.Error())
	}
	return appDomains, nil
}

func (r *AppDomainRepositoryImpl) DeleteAppDomain(sourceDomain string) error {
	_, err := r.DbConnector.GetDB().Exec(`DELETE FROM app_domains WHERE source_domain = $1`, sourceDomain)
	if err != nil {
		return u.Logger.NewError(err.Error())
	}
	return nil
}
