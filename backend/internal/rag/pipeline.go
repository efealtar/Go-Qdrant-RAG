package rag

import (
	"context"
	"fmt"
	"strings"

	"ittrends-rag/internal/embeddings"
	"ittrends-rag/internal/llm"
	"ittrends-rag/internal/models"
	"ittrends-rag/internal/vectordb"
)

const systemPrompt = `You are an expert IT market analyst and technology advisor. You have deep knowledge of current technology trends, job markets, programming languages, cloud computing, AI/ML, cybersecurity, and the broader technology industry.

Answer questions based on the provided context documents. Be insightful, specific, and reference concrete data when available. Format your responses clearly with sections if appropriate. If the context doesn't cover something, say so and provide your general knowledge.

Always be helpful and give actionable insights for IT professionals, job seekers, and technology decision makers.`

type Pipeline struct {
	embedder *embeddings.Client
	vectorDB *vectordb.QdrantClient
	llmClient *llm.Client
}

func NewPipeline(embedder *embeddings.Client, db *vectordb.QdrantClient, llmClient *llm.Client) *Pipeline {
	return &Pipeline{
		embedder:  embedder,
		vectorDB:  db,
		llmClient: llmClient,
	}
}

type QueryResult struct {
	TokenCh <-chan string
	Sources []models.Source
}

func (p *Pipeline) Query(ctx context.Context, question string) (*QueryResult, error) {
	// 1. Embed the question
	embedding, err := p.embedder.Embed(ctx, question)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %w", err)
	}

	// 2. Search Qdrant for relevant chunks
	docs, err := p.vectorDB.Search(ctx, embedding, 5)
	if err != nil {
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	// 3. Build sources list
	sources := make([]models.Source, 0, len(docs))
	for _, d := range docs {
		sources = append(sources, models.Source{
			Title:     d.Title,
			Category:  d.Category,
			SourceURL: d.SourceURL,
			Year:      d.Year,
		})
	}

	// 4. Build context string from retrieved docs
	var contextBuilder strings.Builder
	contextBuilder.WriteString("Here are relevant IT trend documents to inform your answer:\n\n")
	for i, doc := range docs {
		contextBuilder.WriteString(fmt.Sprintf("--- Document %d: %s (%s, %d) ---\n%s\n\n",
			i+1, doc.Title, doc.Category, doc.Year, doc.Content))
	}

	// 5. Build messages for GPT-4o
	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("%s\n\nQuestion: %s", contextBuilder.String(), question)},
	}

	// 6. Stream from GPT-4o
	tokenCh, err := p.llmClient.StreamChat(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("LLM stream failed: %w", err)
	}

	return &QueryResult{TokenCh: tokenCh, Sources: sources}, nil
}
