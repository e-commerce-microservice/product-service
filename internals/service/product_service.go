package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	productpb "github.com/e-commerce-microservice/product-service/gen"
	"github.com/e-commerce-microservice/product-service/internals/repo"
	"github.com/e-commerce-microservice/product-service/internals/utils"
)

type ProductService struct {
	productpb.UnimplementedProductServiceServer
	repo *repo.ProductRepo
}

func NewProductService(r *repo.ProductRepo) *ProductService {
	return &ProductService{repo: r}
}

func (s *ProductService) GetProduct(ctx context.Context, req *productpb.GetProductRequest) (*productpb.GetProductResponse, error) {
	id, err := strconv.Atoi(req.Id)
	if err != nil {
		return nil, errors.New("invalid product ID")
	}

	p, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &productpb.GetProductResponse{Product: productResponseConverter(p)}, nil
}

func (s *ProductService) CreateProduct(ctx context.Context, req *productpb.CreateProductRequest) (*productpb.CreateProductResponse, error) {
	sku := utils.GenerateSKU(req.Name)

	p := &repo.Product{
		Name:         req.Name,
		Price:        req.Price,
		MainCategory: req.MainCategory,
		SubCategory:  req.SubCategory,
		Brand:        req.Brand,
		Description:  req.Description,
		ProductSku:   sku,
		Image:        req.ImageUrl,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	id, err := s.repo.CreateProduct(ctx, p)

	if err != nil {
		return nil, err
	}

	fmt.Println("id", id)

	return &productpb.CreateProductResponse{Id: id}, nil
}

func productResponseConverter(p *repo.Product) *productpb.Product {
	return &productpb.Product{
		Id:           p.ID.Hex(),
		Name:         p.Name,
		Price:        p.Price,
		MainCategory: p.MainCategory,
		SubCategory:  p.SubCategory,
		Brand:        p.Brand,
		Description:  p.Description,
		ProductSku:   p.ProductSku,
		ImageUrl:     p.Image,
	}
}
