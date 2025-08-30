package job

import (
	model "data_parser/services/structures"
	"sync"
)

type Manager struct {
	jobs map[string]*model.Job
	mu   sync.RWMutex
}

func CreateNewManager() *Manager {
	return &Manager{jobs: make(map[string]*model.Job)}
}

func (m *Manager) Get(id string) (*model.Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	job, ok := m.jobs[id]
	return job, ok
}

func (m *Manager) Add(job *model.Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[job.ID] = job
}
