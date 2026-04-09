package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"personal-financial-agent/config"
	"personal-financial-agent/models"
	"personal-financial-agent/services"
)

type FinancialAgentHandler struct {
	service *services.FinancialAgentService
}

func NewFinancialAgentHandler(cfg *config.Config) *FinancialAgentHandler {
	openRouter := services.NewOpenRouterService(cfg)
	return &FinancialAgentHandler{
		service: services.NewFinancialAgentService(openRouter),
	}
}

func (h *FinancialAgentHandler) StartChat(c *gin.Context) {
	var req models.StartChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.StartSession(req.Profile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FinancialAgentHandler) ContinueChat(c *gin.Context) {
	var req models.ContinueChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.ContinueSession(req.SessionID, req.Message)
	if err != nil {
		if errors.Is(err, services.ErrSessionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, services.ErrInjectionDetected) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *FinancialAgentHandler) GetInvestmentPlan(c *gin.Context) {
	var req models.InvestmentPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.GetInvestmentPlan(req.SessionID)
	if err != nil {
		if errors.Is(err, services.ErrSessionNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
