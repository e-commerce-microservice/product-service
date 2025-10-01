package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/e-commerce-microservice/product-service/internals/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

var DB *mongo.Client

type mongoClient struct {
	client      *mongo.Client
	mongoConfig config.Mongo
}

type GetDocumentParam struct {
	Filter     bson.M
	Projection bson.M
	Sort       bson.D
	Limit      int64
}
type IMongoClient interface {
	GetCollection(string) *mongo.Collection
	CreateOneDocument(string, any) (*mongo.InsertOneResult, error)
	GetDocument(collectionName string, param GetDocumentParam) *mongo.SingleResult
	DeleteDocument(collectionName string, filter bson.M) (*mongo.DeleteResult, error)
	UpdateDocument(cocollectionName string, filter bson.M, updateBody bson.M) (*mongo.UpdateResult, error)
	UpdateDocuments(cocollectionName string, filter bson.M, updateBody bson.M) (*mongo.UpdateResult, error)
	GetDocuments(collectionName string, param GetDocumentParam) ([]any, error)
}

func Connect(cfg config.Config) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	mongoClient, err := mongo.Connect(
		ctx,
		options.Client().ApplyURI(cfg.Mongo.Uri),
	)

	defer func() {
		cancel()

		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Fatalf("mongodb disconnect error : %v", err)
		}
	}()

	if err != nil {
		log.Fatalf("connection error :%v", err)
		return
	}

	err = mongoClient.Ping(ctx, readpref.Primary())

	if err != nil {
		log.Fatalf("ping mongodb error :%v", err)
		return
	}
	fmt.Println("Successfully connected to db")

	DB = mongoClient
}

func NewMongoClient(mongoConfig config.Config) (IMongoClient, error) {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoConfig.Mongo.Uri))
	if err != nil {
		return nil, err
	}

	err = client.Ping(context.Background(), nil)
	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to MongoDB")

	return &mongoClient{
		client:      client,
		mongoConfig: mongoConfig.Mongo,
	}, nil
}

func (client *mongoClient) GetCollection(collectionName string) *mongo.Collection {
	collection := client.client.Database(client.mongoConfig.Database).Collection(collectionName)
	return collection
}

func getContextWithTimeout(client *mongoClient) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), client.mongoConfig.Timeout)
}

func (client *mongoClient) CreateOneDocument(collectionName string, doc any) (*mongo.InsertOneResult, error) {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()

	collection := client.GetCollection(collectionName)
	return collection.InsertOne(ctx, doc)
}

func (client *mongoClient) GetDocument(collectionName string, params GetDocumentParam) *mongo.SingleResult {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()

	collection := client.GetCollection(collectionName)
	return collection.FindOne(ctx, params.Filter, options.FindOne().SetProjection(params.Projection))
}

func (client *mongoClient) DeleteDocument(collectionName string, filter bson.M) (*mongo.DeleteResult, error) {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()

	collection := client.GetCollection(collectionName)
	return collection.DeleteOne(ctx, filter)
}

func (client *mongoClient) GetDocuments(collectionName string, param GetDocumentParam) ([]any, error) {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()
	var result []any

	collection := client.GetCollection(collectionName)
	cursor, err := collection.Find(ctx, param.Filter, options.Find().SetProjection(param.Projection).SetSort(param.Sort).SetLimit(param.Limit))
	if err != nil {
		return nil, err
	}

	// var people []
	for cursor.Next(ctx) {
		var item any
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

func (client *mongoClient) UpdateDocument(collectionName string, filter bson.M, updateBody bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()

	collection := client.GetCollection(collectionName)
	return collection.UpdateOne(ctx, filter, updateBody)
}

func (client *mongoClient) UpdateDocuments(collectionName string, filter bson.M, updateBody bson.M) (*mongo.UpdateResult, error) {
	ctx, cancel := getContextWithTimeout(client)
	defer cancel()

	collection := client.GetCollection(collectionName)
	return collection.UpdateMany(ctx, filter, updateBody)
}
