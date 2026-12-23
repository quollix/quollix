package backups

import (
	"server/apps_basic"
	"server/certificates"
	"server/networking"

	u "github.com/quollix/common/utils"
	"golang.org/x/sync/errgroup"
)

type DatabaseCacheService interface {
	Reload() error
}

type DatabaseCacheServiceImpl struct {
	AppRegistry        apps_basic.AppRegistry
	RedirectService    networking.RedirectService
	AppDomainService   networking.AppDomainService
	CertificateService certificates.CertificateService
	CertificateCache   certificates.CertificateCache
}

func (s *DatabaseCacheServiceImpl) Reload() error {
	var group errgroup.Group
	group.Go(s.AppRegistry.Initialize)
	group.Go(s.RedirectService.Initialize)
	group.Go(s.AppDomainService.Initialize)
	group.Go(s.reloadCertificate)
	if err := group.Wait(); err != nil {
		return u.Logger.NewError(err.Error())
	}
	return nil
}

func (s *DatabaseCacheServiceImpl) reloadCertificate() error {
	bundle, err := s.CertificateService.GetCurrentCertificate()
	if err != nil {
		return err
	}
	s.CertificateCache.SetCertificate(bundle.GetTlsCertificate())
	return nil
}
