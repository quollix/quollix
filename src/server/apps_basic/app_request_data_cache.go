package apps_basic

import (
	"sync"
)

type AppRequestDataCache interface {
	Lookup(appName string) (*AppRequestData, bool)
	Update(app AppRequestData)
	Delete(appId int)
	Replace(apps []AppRequestData)
}

type AppRequestDataCacheImpl struct {
	mutex       sync.RWMutex
	byName      map[string]AppRequestData
	nameByAppId map[int]string
}

func NewAppRequestDataCache() *AppRequestDataCacheImpl {
	return &AppRequestDataCacheImpl{byName: make(map[string]AppRequestData), nameByAppId: make(map[int]string)}
}

func (c *AppRequestDataCacheImpl) Replace(apps []AppRequestData) {
	byName := make(map[string]AppRequestData, len(apps))
	nameByAppId := make(map[int]string, len(apps))
	for _, app := range apps {
		byName[app.AppName] = app
		nameByAppId[app.AppId] = app.AppName
	}
	c.mutex.Lock()
	c.byName = byName
	c.nameByAppId = nameByAppId
	c.mutex.Unlock()
}

func (c *AppRequestDataCacheImpl) Lookup(appName string) (*AppRequestData, bool) {
	c.mutex.RLock()
	app, found := c.byName[appName]
	c.mutex.RUnlock()
	return &app, found
}

func (c *AppRequestDataCacheImpl) Update(app AppRequestData) {
	c.mutex.Lock()
	if oldName, found := c.nameByAppId[app.AppId]; found {
		delete(c.byName, oldName)
	}
	for existingAppId, appName := range c.nameByAppId {
		if existingAppId != app.AppId && appName == app.AppName {
			delete(c.nameByAppId, existingAppId)
		}
	}
	c.byName[app.AppName] = app
	c.nameByAppId[app.AppId] = app.AppName
	c.mutex.Unlock()
}

func (c *AppRequestDataCacheImpl) Delete(appId int) {
	c.mutex.Lock()
	if appName, found := c.nameByAppId[appId]; found {
		delete(c.byName, appName)
		delete(c.nameByAppId, appId)
	}
	c.mutex.Unlock()
}
