package vectordb

import (
	"context"
	"fmt"
	"ittrends-rag/internal/models"

	pb "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	collectionName = "it_trends"
	vectorSize     = 1536 // text-embedding-3-small dimension
)

type QdrantClient struct {
	conn        *grpc.ClientConn
	collections pb.CollectionsClient
	points      pb.PointsClient
}

func NewQdrantClient(host string, port int) (*QdrantClient, error) {
	conn, err := grpc.NewClient(fmt.Sprintf("%s:%d", host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &QdrantClient{
		conn:        conn,
		collections: pb.NewCollectionsClient(conn),
		points:      pb.NewPointsClient(conn),
	}, nil
}

func (q *QdrantClient) EnsureCollection(ctx context.Context) error {
	_, err := q.collections.Get(ctx, &pb.GetCollectionInfoRequest{CollectionName: collectionName})
	if err == nil {
		return nil // already exists
	}

	size := uint64(vectorSize)
	_, err = q.collections.Create(ctx, &pb.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: &pb.VectorsConfig{
			Config: &pb.VectorsConfig_Params{
				Params: &pb.VectorParams{
					Size:     size,
					Distance: pb.Distance_Cosine,
				},
			},
		},
	})
	return err
}

func (q *QdrantClient) CountPoints(ctx context.Context) (uint64, error) {
	resp, err := q.collections.Get(ctx, &pb.GetCollectionInfoRequest{CollectionName: collectionName})
	if err != nil {
		return 0, err
	}
	if resp.Result.PointsCount == nil {
		return 0, nil
	}
	return *resp.Result.PointsCount, nil
}

func (q *QdrantClient) Upsert(ctx context.Context, doc models.Document) error {
	point := &pb.PointStruct{
		Id: &pb.PointId{PointIdOptions: &pb.PointId_Uuid{Uuid: doc.ID}},
		Vectors: &pb.Vectors{VectorsOptions: &pb.Vectors_Vector{
			Vector: &pb.Vector{Data: doc.Embedding},
		}},
		Payload: map[string]*pb.Value{
			"title":      {Kind: &pb.Value_StringValue{StringValue: doc.Title}},
			"category":   {Kind: &pb.Value_StringValue{StringValue: doc.Category}},
			"content":    {Kind: &pb.Value_StringValue{StringValue: doc.Content}},
			"source_url": {Kind: &pb.Value_StringValue{StringValue: doc.SourceURL}},
			"year":       {Kind: &pb.Value_IntegerValue{IntegerValue: int64(doc.Year)}},
		},
	}

	_, err := q.points.Upsert(ctx, &pb.UpsertPoints{
		CollectionName: collectionName,
		Points:         []*pb.PointStruct{point},
	})
	return err
}

func (q *QdrantClient) Search(ctx context.Context, embedding []float32, topK uint64) ([]models.Document, error) {
	resp, err := q.points.Search(ctx, &pb.SearchPoints{
		CollectionName: collectionName,
		Vector:         embedding,
		Limit:          topK,
		WithPayload:    &pb.WithPayloadSelector{SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true}},
	})
	if err != nil {
		return nil, err
	}

	var docs []models.Document
	for _, r := range resp.Result {
		payload := r.Payload
		year := int(payload["year"].GetIntegerValue())
		docs = append(docs, models.Document{
			Title:     payload["title"].GetStringValue(),
			Category:  payload["category"].GetStringValue(),
			Content:   payload["content"].GetStringValue(),
			SourceURL: payload["source_url"].GetStringValue(),
			Year:      year,
		})
	}
	return docs, nil
}

func (q *QdrantClient) Close() {
	q.conn.Close()
}
