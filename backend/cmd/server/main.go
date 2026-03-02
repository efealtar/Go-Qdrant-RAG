package main

import (
	"context"
	"log"
	"os"

	"ittrends-rag/internal/api"
	"ittrends-rag/internal/embeddings"
	"ittrends-rag/internal/llm"
	"ittrends-rag/internal/rag"
	"ittrends-rag/internal/seeder"
	"ittrends-rag/internal/vectordb"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	qdrantHost := getEnv("QDRANT_HOST", "localhost")
	qdrantPort := 6334 // gRPC port

	// Initialize clients
	embedder := embeddings.NewClient(apiKey)
	llmClient := llm.NewClient(apiKey)

	log.Printf("Connecting to Qdrant at %s:%d", qdrantHost, qdrantPort)
	qdrant, err := vectordb.NewQdrantClient(qdrantHost, qdrantPort)
	if err != nil {
		log.Fatalf("Failed to connect to Qdrant: %v", err)
	}
	defer qdrant.Close()

	ctx := context.Background()

	// Ensure collection exists
	if err := qdrant.EnsureCollection(ctx); err != nil {
		log.Fatalf("Failed to ensure Qdrant collection: %v", err)
	}

	// Seed documents if needed
	dataPath := getEnv("DATA_PATH", "./data/it_trends.json")
	s := seeder.NewSeeder(embedder, qdrant)
	if err := s.SeedIfEmpty(ctx, dataPath); err != nil {
		log.Fatalf("Failed to seed documents: %v", err)
	}

	// Build RAG pipeline
	pipeline := rag.NewPipeline(embedder, qdrant, llmClient)

	// Build and run HTTP server
	chatHandler := api.NewChatHandler(pipeline)
	router := api.NewRouter(chatHandler)

	port := getEnv("PORT", "8080")
	log.Printf("🚀 IT Trends RAG API running on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
