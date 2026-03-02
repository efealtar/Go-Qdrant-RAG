package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ittrends-rag/internal/models"
	"ittrends-rag/internal/rag"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	pipeline *rag.Pipeline
}

func NewChatHandler(pipeline *rag.Pipeline) *ChatHandler {
	return &ChatHandler{pipeline: pipeline}
}

func (h *ChatHandler) Chat(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.ConversationID == "" {
		req.ConversationID = uuid.New().String()
	}

	ctx := c.Request.Context()
	result, err := h.pipeline.Query(ctx, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	c.Stream(func(w io.Writer) bool {
		for token := range result.TokenCh {
			event := models.SSEEvent{Token: token, Done: false}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			c.Writer.Flush()
		}

		// Send final event with sources
		final := models.SSEEvent{Done: true, Sources: result.Sources}
		data, _ := json.Marshal(final)
		fmt.Fprintf(w, "data: %s\n\n", data)
		c.Writer.Flush()
		return false
	})
}

func (h *ChatHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "IT Trends RAG API"})
}
