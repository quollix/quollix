package networking

import (
	"server/configs"
	"sync"

	"github.com/quollix/common/quollix/api"
)

type AppDomainService interface {
	Initialize() error
	AddAppDomain(appDomain api.AppDomainDto) error
	ListAppDomains() ([]api.AppDomainDto, error)
	DeleteAppDomain(sourceDomain string) error
	Lookup(domain string) (string, bool)
}

type AppDomainServiceImpl struct {
	writeMutex     sync.Mutex
	configsService configs.ConfigsService
	repository     AppDomainRepository
	cacheMutex     sync.RWMutex
	bySource       map[string]string
}

func NewAppDomainService(repository AppDomainRepository, configsService configs.ConfigsService) *AppDomainServiceImpl {
	return &AppDomainServiceImpl{
		repository:     repository,
		configsService: configsService,
		bySource:       make(map[string]string),
	}
}

func (s *AppDomainServiceImpl) Initialize() error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	appDomains, err := s.repository.ListAppDomains()
	if err != nil {
		return err
	}

	bySource := make(map[string]string, len(appDomains))
	for _, appDomain := range appDomains {
		bySource[appDomain.SourceDomain] = appDomain.ContainerName
	}

	s.cacheMutex.Lock()
	s.bySource = bySource
	s.cacheMutex.Unlock()
	return nil
}

func (s *AppDomainServiceImpl) AddAppDomain(appDomain api.AppDomainDto) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := validateSourceDomain(s.configsService, appDomain.SourceDomain); err != nil {
		return err
	}

	if err := s.repository.AddAppDomain(appDomain); err != nil {
		return err
	}

	s.cacheMutex.Lock()
	s.bySource[appDomain.SourceDomain] = appDomain.ContainerName
	s.cacheMutex.Unlock()
	return nil
}

func (s *AppDomainServiceImpl) ListAppDomains() ([]api.AppDomainDto, error) {
	return s.repository.ListAppDomains()
}

func (s *AppDomainServiceImpl) DeleteAppDomain(sourceDomain string) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := s.repository.DeleteAppDomain(sourceDomain); err != nil {
		return err
	}

	s.cacheMutex.Lock()
	delete(s.bySource, sourceDomain)
	s.cacheMutex.Unlock()
	return nil
}

func (s *AppDomainServiceImpl) Lookup(domain string) (string, bool) {
	s.cacheMutex.RLock()
	containerName, found := s.bySource[domain]
	s.cacheMutex.RUnlock()
	return containerName, found
}
