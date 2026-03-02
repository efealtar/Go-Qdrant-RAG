package models

// Document represents a knowledge base chunk
type Document struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Category   string  `json:"category"`
	Content    string  `json:"content"`
	SourceURL  string  `json:"source_url"`
	Year       int     `json:"year"`
	Embedding  []float32 `json:"embedding,omitempty"`
}

// ChatRequest is the incoming chat payload
type ChatRequest struct {
	Message        string `json:"message" binding:"required"`
	ConversationID string `json:"conversation_id"`
}

// SSEEvent is sent back over SSE
type SSEEvent struct {
	Token   string     `json:"token"`
	Done    bool       `json:"done"`
	Sources []Source   `json:"sources,omitempty"`
}

// Source is a cited document chunk
type Source struct {
	Title     string `json:"title"`
	Category  string `json:"category"`
	SourceURL string `json:"source_url"`
	Year      int    `json:"year"`
}
