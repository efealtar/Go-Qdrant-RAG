package seeder

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"ittrends-rag/internal/embeddings"
	"ittrends-rag/internal/models"
	"ittrends-rag/internal/vectordb"
)

type Seeder struct {
	embedder *embeddings.Client
	vectorDB *vectordb.QdrantClient
}

func NewSeeder(embedder *embeddings.Client, db *vectordb.QdrantClient) *Seeder {
	return &Seeder{embedder: embedder, vectorDB: db}
}

func (s *Seeder) SeedIfEmpty(ctx context.Context, dataPath string) error {
	count, err := s.vectorDB.CountPoints(ctx)
	if err != nil {
		return fmt.Errorf("failed to count points: %w", err)
	}
	if count > 0 {
		fmt.Printf("✅ Qdrant already has %d documents, skipping seed\n", count)
		return nil
	}

	fmt.Println("📚 Seeding IT trends knowledge base...")
	data, err := os.ReadFile(dataPath)
	if err != nil {
		return fmt.Errorf("failed to read data file: %w", err)
	}

	var docs []models.Document
	if err := json.Unmarshal(data, &docs); err != nil {
		return fmt.Errorf("failed to parse documents: %w", err)
	}

	for i, doc := range docs {
		fmt.Printf("  Embedding (%d/%d): %s\n", i+1, len(docs), doc.Title)
		embedding, err := s.embedder.Embed(ctx, doc.Title+" "+doc.Content)
		if err != nil {
			return fmt.Errorf("embedding failed for %s: %w", doc.ID, err)
		}
		doc.Embedding = embedding
		if err := s.vectorDB.Upsert(ctx, doc); err != nil {
			return fmt.Errorf("upsert failed for %s: %w", doc.ID, err)
		}
	}

	fmt.Printf("✅ Seeded %d documents into Qdrant\n", len(docs))
	return nil
}
