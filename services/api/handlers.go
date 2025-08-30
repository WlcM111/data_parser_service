package api

import (
	"data_parser/services/job"
	"data_parser/services/parser"
	model "data_parser/services/structures"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	Manager *job.Manager
	Cfg     parser.Config
}

func CreateNewHandler(m *job.Manager, cfg parser.Config) *Handler {
	return &Handler{Manager: m, Cfg: cfg}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.POST("/parse", h.parseHandler)
	r.GET("/result/:id", h.resultHandler)
}

func (h *Handler) parseHandler(c *gin.Context) {
	var req model.ScrapeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jobNew := &model.Job{
		ID:       uuid.New().String(),
		Selector: req.Selector,
		Results:  make(map[string]string),
		Status:   model.StatusPending,
	}

	for _, url := range req.URLs {
		jobNew.Results[url] = ""
	}

	h.Manager.Add(jobNew)

	go job.RunNewJob(jobNew, h.Cfg)

	c.JSON(http.StatusAccepted, gin.H{"jobID": jobNew.ID})
}

func (h *Handler) resultHandler(c *gin.Context) {
	id := c.Param("id")
	job, ok := h.Manager.Get(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	job.Mu.Lock()
	defer job.Mu.Unlock()
	c.JSON(http.StatusOK, job)
}
