package service

import (
	"context"

	"payment-order-api/internal/model"
	"payment-order-api/internal/repository"
)

type ProductService struct {
	products repository.ProductRepository
}

func NewProductService(products repository.ProductRepository) *ProductService {
	return &ProductService{products: products}
}

func (s *ProductService) Create(ctx context.Context, product model.Product) (model.Product, error) {
	return s.products.CreateProduct(ctx, product)
}

func (s *ProductService) List(ctx context.Context) ([]model.Product, error) {
	return s.products.ListProducts(ctx)
}

func (s *ProductService) Get(ctx context.Context, id int64) (model.Product, error) {
	return s.products.GetProduct(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, product model.Product) (model.Product, error) {
	return s.products.UpdateProduct(ctx, product)
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	return s.products.DeleteProduct(ctx, id)
}
