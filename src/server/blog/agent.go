package blog

import (
	"runtime/debug"
	"time"

	u "github.com/quollix/common/utils"
)

const agentCheckInterval = 5 * time.Minute

type Agent interface {
	StartBlogAgentDaemon()
}

type AgentImpl struct {
	BlogService BlogService
	OsWrapper   u.OsWrapper
}

func (a *AgentImpl) StartBlogAgentDaemon() {
	go a.run()
}

func (a *AgentImpl) run() {
	for {
		func() {
			defer func() {
				if recoveredValue := recover(); recoveredValue != nil {
					u.Logger.Error("blog agent panicked", "panic_cause", recoveredValue, "stack", string(debug.Stack()))
				}
			}()
			if err := a.BlogService.RefreshLatestArticleDateIfDue(); err != nil {
				u.Logger.Error(err)
			}
		}()
		a.OsWrapper.Sleep(agentCheckInterval)
	}
}
