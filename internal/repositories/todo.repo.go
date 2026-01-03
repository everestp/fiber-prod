package repositories

import (
	"context"

	"github.com/everestp/fiber-prod/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type TodoRepository struct {
	collection *mongo.Collection
}

func NewTodoRepository(db *mongo.Database) *TodoRepository {
	return &TodoRepository{
		collection: db.Collection("todos"),
	}
}

func (r *TodoRepository) FindAll() ([]models.Todo, error) {
	var todos []models.Todo

	cursor, err := r.collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}

	if err := cursor.All(context.Background(), &todos); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *TodoRepository) Create(todo *models.Todo) error {
	res, err := r.collection.InsertOne(context.Background(), todo)
	if err != nil {
		return err
	}
	todo.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}
