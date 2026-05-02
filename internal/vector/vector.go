package vector

import (
	"context"
	"fmt"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/protobuf/types/known/structpb"
)

// Manager 向量数据库管理器
type Manager struct {
	client     *qdrant.Client
	collection string
}

// NewManager 创建向量数据库管理器
func NewManager(endpoint string, collection string) (*Manager, error) {
	client, err := qdrant.NewClient(
		qdrant.WithGRPCAddress(endpoint),
	)
	if err != nil {
		return nil, err
	}

	manager := &Manager{
		client:     client,
		collection: collection,
	}

	if err := manager.ensureCollection(); err != nil {
		return nil, err
	}

	return manager, nil
}

func (m *Manager) ensureCollection() error {
	ctx := context.Background()

	exists, err := m.client.CollectionExists(ctx, m.collection)
	if err != nil {
		return err
	}

	if !exists {
		_, err := m.client.CreateCollection(ctx, &qdrant.CreateCollection{
			Name: m.collection,
			Vectors: getVectorParams(),
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func getVectorParams() *qdrant.VectorsConfig {
	return qdrant.NewVectorsConfigFromSingleField(
		qdrant.NewVectorParams(qdrant.Distance_Cosine, 1536),
	)
}

func (m *Manager) AddVector(id string, text string, vector []float32) error {
	ctx := context.Background()

	point := qdrant.NewPoint(id).WithVector(vector).WithPayload(map[string]interface{}{
		"text": text,
	})

	_, err := m.client.Upsert(ctx, m.collection, []*qdrant.Point{point})
	return err
}

func (m *Manager) SearchVector(queryVector []float32, limit int) ([]*qdrant.ScoredPoint, error) {
	ctx := context.Background()

	searchParams := &qdrant.SearchParams{}

	result, err := m.client.Search(ctx, &qdrant.SearchRequest{
		CollectionName: m.collection,
		Vector:         queryVector,
		Limit:          uint64(limit),
		Params:         searchParams,
	})
	if err != nil {
		return nil, err
	}

	return result.GetResult(), nil
}

func (m *Manager) DeleteVector(id string) error {
	ctx := context.Background()

	_, err := m.client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: m.collection,
		Points:         []string{id},
	})
	return err
}

func (m *Manager) GetVector(id string) (*qdrant.Point, error) {
	ctx := context.Background()

	result, err := m.client.Get(ctx, &qdrant.GetPoints{
		CollectionName: m.collection,
		Ids:           []string{id},
	})
	if err != nil {
		return nil, err
	}

	points := result.GetResult()
	if len(points) == 0 {
		return nil, fmt.Errorf("vector not found: %s", id)
	}

	return points[0], nil
}

func (m *Manager) Close() error {
	return m.client.Close()
}
