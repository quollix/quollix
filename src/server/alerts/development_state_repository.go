package alerts

import (
	"sync"
	"time"
)

type DevelopmentStateRepository struct {
	mutex sync.RWMutex
	state *RuntimeState
}

func NewDevelopmentStateRepository() *DevelopmentStateRepository {
	repository := &DevelopmentStateRepository{}
	repository.Reset()
	return repository
}

func (r *DevelopmentStateRepository) Read() (*RuntimeState, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	state := *r.state
	return &state, nil
}

func (r *DevelopmentStateRepository) Save(state *RuntimeState) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	stateCopy := *state
	r.state = &stateCopy
	return nil
}

func (r *DevelopmentStateRepository) ToggleFiringAlert() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.state.CPUUsage.Status == AlertStatusFiring {
		r.state.CPUUsage.Status = AlertStatusHealthy
	} else {
		r.state.CPUUsage.Status = AlertStatusFiring
	}
}

func (r *DevelopmentStateRepository) Reset() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	state := DefaultRuntimeState()
	state.MemoryUsage = AlertRuntimeState{
		Status:       AlertStatusPending,
		PendingSince: time.Now().UTC(),
	}
	r.state = state
}
