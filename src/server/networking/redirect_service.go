package networking

import (
	"strings"
	"sync"

	"server/configs"

	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

const SelfRedirectError = "source and target domains must differ"

const ReservedSourceDomainError = "the Quollix domain cannot be used as a source domain"

type RedirectService interface {
	Initialize() error
	AddRedirect(redirect api.RedirectDto) error
	ListRedirects() ([]api.RedirectDto, error)
	DeleteRedirect(sourceDomain string) error
	Lookup(domain string) (string, bool)
}

type RedirectServiceImpl struct {
	writeMutex     sync.Mutex
	configsService configs.ConfigsService
	repository     RedirectRepository
	cacheMutex     sync.RWMutex
	bySource       map[string]string
}

func NewRedirectService(repository RedirectRepository, configsService configs.ConfigsService) *RedirectServiceImpl {
	return &RedirectServiceImpl{
		repository:     repository,
		configsService: configsService,
		bySource:       make(map[string]string),
	}
}

func (s *RedirectServiceImpl) Initialize() error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	redirects, err := s.repository.ListRedirects()
	if err != nil {
		return err
	}

	bySource := make(map[string]string, len(redirects))
	for _, redirect := range redirects {
		bySource[redirect.SourceDomain] = redirect.TargetDomain
	}

	s.cacheMutex.Lock()
	s.bySource = bySource
	s.cacheMutex.Unlock()
	return nil
}

func (s *RedirectServiceImpl) AddRedirect(redirect api.RedirectDto) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := validateSourceDomain(s.configsService, redirect.SourceDomain); err != nil {
		return err
	}

	if strings.EqualFold(redirect.SourceDomain, redirect.TargetDomain) {
		return u.Logger.NewError(SelfRedirectError)
	}

	if err := s.repository.AddRedirect(redirect); err != nil {
		return err
	}

	s.cacheMutex.Lock()
	s.bySource[redirect.SourceDomain] = redirect.TargetDomain
	s.cacheMutex.Unlock()
	return nil
}

func (s *RedirectServiceImpl) ListRedirects() ([]api.RedirectDto, error) {
	return s.repository.ListRedirects()
}

func (s *RedirectServiceImpl) DeleteRedirect(sourceDomain string) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := s.repository.DeleteRedirect(sourceDomain); err != nil {
		return err
	}

	s.cacheMutex.Lock()
	delete(s.bySource, sourceDomain)
	s.cacheMutex.Unlock()
	return nil
}

func (s *RedirectServiceImpl) Lookup(domain string) (string, bool) {
	s.cacheMutex.RLock()
	targetDomain, found := s.bySource[domain]
	s.cacheMutex.RUnlock()
	return targetDomain, found
}

func validateSourceDomain(service configs.ConfigsService, sourceDomain string) error {
	baseDomain, err := service.GetBaseDomain()
	if err != nil {
		return err
	}
	if strings.EqualFold(sourceDomain, "quollix."+baseDomain) {
		return u.Logger.NewError(ReservedSourceDomainError)
	}
	return nil
}
