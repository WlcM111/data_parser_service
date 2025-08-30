package model

import "sync"

type JobStatus string

const (
	StatusPending JobStatus = "pending"
	StatusRunning JobStatus = "running"
	StatusDone    JobStatus = "done"
	StatusFailed  JobStatus = "failed"
)

type ScrapeRequest struct {
	URLs     []string `json:"urls" binding:"required"`
	Selector string   `json:"selector" binding:"required"`
}

type Job struct {
	ID       string            `json:"id"`
	Selector string            `json:"selector"`
	Results  map[string]string `json:"results"`
	Status   JobStatus         `json:"status"`
	Error    string            `json:"error,omitempty"`
	Mu       sync.Mutex
}
