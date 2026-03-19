package master

import (
	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Scheduler handles agent scheduling - selecting the best worker for a task.
type Scheduler struct {
	// LoadThreshold is the maximum load percentage a worker can have
	LoadThreshold int
}

// NewScheduler creates a new Scheduler with default settings.
func NewScheduler() *Scheduler {
	return &Scheduler{
		LoadThreshold: 80, // Workers with load > 80% are considered overloaded
	}
}

// AgentInfo contains scheduling information for a worker.
type AgentMeta struct {
	Info       msgprotocol.AgentInfo
	Load       int // 0-100
	Capabilites []string
}

// ScheduleTask selects the best worker for a task based on load and capabilities.
func (s *Scheduler) ScheduleTask(task msgprotocol.TaskPayload, workers []AgentMeta) *msgprotocol.AgentInfo {
	if len(workers) == 0 {
		return nil
	}

	// Filter out offline workers
	availableWorkers := make([]AgentMeta, 0)
	for _, w := range workers {
		if w.Info.Status != msgprotocol.AgentStatusOffline {
			availableWorkers = append(availableWorkers, w)
		}
	}

	if len(availableWorkers) == 0 {
		return nil
	}

	// Find the best worker based on:
	// 1. Load (prefer less loaded workers)
	// 2. Capabilities (prefer workers with matching capabilities)
	bestWorker := &availableWorkers[0]
	bestScore := s.calculateScore(task, *bestWorker)

	for i := 1; i < len(availableWorkers); i++ {
		score := s.calculateScore(task, availableWorkers[i])
		if score > bestScore {
			bestScore = score
			bestWorker = &availableWorkers[i]
		}
	}

	// Check if the best worker is overloaded
	if bestWorker.Load > s.LoadThreshold {
		// Still return the best available, but could implement fallback logic
	}

	return &bestWorker.Info
}

// calculateScore calculates a score for a worker-task match.
// Higher score = better match.
func (s *Scheduler) calculateScore(task msgprotocol.TaskPayload, worker AgentMeta) int {
	score := 100 // Base score

	// Penalize high load (inverse - lower load = higher score)
	score -= worker.Load

	// Bonus for matching capabilities
	if requiredCaps, ok := task.Data["required_capabilities"].([]interface{}); ok {
		for _, rc := range requiredCaps {
			rcStr, ok := rc.(string)
			if !ok {
				continue
			}
			for _, wc := range worker.Capabilites {
				if rcStr == wc {
					score += 10
					break
				}
			}
		}
	}

	// Bonus for idle workers
	if worker.Info.Status == msgprotocol.AgentStatusIdle {
		score += 20
	}

	return score
}
