package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/e-commerce-microservice/product-service/internals/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Product struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Name         string             `bson:"name"`
	Price        float64            `bson:"price"`
	MainCategory string             `bson:"main_category"`
	SubCategory  string             `bson:"sub_category"`
	Brand        string             `bson:"brand"`
	Description  string             `bson:"description"`
	ProductSku   string             `bson:"product_sku"`
	Image        string             `bson:"image"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type ProductRepo struct {
	DB db.IMongoClient
}

func NewProductRepo(DB db.IMongoClient) *ProductRepo {
	return &ProductRepo{DB: DB}
}

func (pr *ProductRepo) GetAllProducts(ctx context.Context) ([]Product, error) {
	items, err := pr.DB.GetDocuments("products", db.GetDocumentParam{
		Filter:     bson.M{},
		Projection: bson.M{},
		Sort:       bson.D{},
		Limit:      100,
	})
	if err != nil {
		return nil, err
	}

	res := make([]Product, 0, len(items))
	for _, raw := range items {
		var p Product
		// items are bson.M; re-marshal/unmarshal or cast
		b, _ := bson.Marshal(raw)
		if err := bson.Unmarshal(b, &p); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, nil
}

func (pr *ProductRepo) GetProductByID(ctx context.Context, id int) (*Product, error) {
	filter := bson.M{"_id": id}
	sr := pr.DB.GetDocument("products", db.GetDocumentParam{
		Filter:     filter,
		Projection: bson.M{},
	})

	if err := sr.Err(); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("product %d: not found", id)
		}
		return nil, err
	}

	var p Product
	if err := sr.Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (pr *ProductRepo) CreateProduct(ctx context.Context, p *Product) (string, error) {

	res, err := pr.DB.CreateOneDocument("products", p)

	if err != nil {
		return "", err
	}

	oid, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return "", fmt.Errorf("inserted id is not ObjectID (got %T)", res.InsertedID)
	}

	return oid.Hex(), nil
}
