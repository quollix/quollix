package apps_basic

import "sync"

type AppRegistry interface {
	Initialize() error
	Lookup(appName string) (*AppRequestData, bool)
	CreateApp(app *RepoApp) (int, error)
	UpdateApp(app *RepoApp) error
	DeleteApp(appId int) error
}

type AppRegistryImpl struct {
	writeMutex sync.Mutex
	AppRepo    AppRepository
	Cache      AppRequestDataCache
}

func NewAppRegistry(appRepo AppRepository, cache AppRequestDataCache) *AppRegistryImpl {
	return &AppRegistryImpl{AppRepo: appRepo, Cache: cache}
}

func (s *AppRegistryImpl) Initialize() error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	apps, err := s.AppRepo.ListApps()
	if err != nil {
		return err
	}
	requestData := make([]AppRequestData, 0, len(apps))
	for i := range apps {
		requestData = append(requestData, appRequestDataFromRepoApp(&apps[i]))
	}
	s.Cache.Replace(requestData)
	return nil
}

func (s *AppRegistryImpl) Lookup(appName string) (*AppRequestData, bool) {
	return s.Cache.Lookup(appName)
}

func (s *AppRegistryImpl) CreateApp(app *RepoApp) (int, error) {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	appId, err := s.AppRepo.CreateApp(app)
	if err != nil {
		return -1, err
	}
	app.AppId = appId
	s.Cache.Update(appRequestDataFromRepoApp(app))
	return appId, nil
}

func (s *AppRegistryImpl) UpdateApp(app *RepoApp) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := s.AppRepo.UpdateApp(app); err != nil {
		return err
	}
	s.Cache.Update(appRequestDataFromRepoApp(app))
	return nil
}

func (s *AppRegistryImpl) DeleteApp(appId int) error {
	s.writeMutex.Lock()
	defer s.writeMutex.Unlock()

	if err := s.AppRepo.DeleteApp(appId); err != nil {
		return err
	}
	s.Cache.Delete(appId)
	return nil
}

func appRequestDataFromRepoApp(app *RepoApp) AppRequestData {
	return AppRequestData{AppId: app.AppId, Maintainer: app.Maintainer, AppName: app.AppName, AccessPolicy: app.AccessPolicy, Port: app.Port}
}
