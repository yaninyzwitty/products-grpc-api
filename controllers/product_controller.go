package controllers

import (
	"context"

	productsv1 "github.com/yaninyzwitty/products-grpc-api/gen/products/v1"
)

type ProductsController struct {
	productsv1.UnimplementedProductServiceServer
}

func NewProductsController() *ProductsController {
	return &ProductsController{}
}

func (c *ProductsController) CreateProduct(_ context.Context, req *productsv1.CreateProductRequest) (*productsv1.CreateProductResponse, error) {
	return nil, nil
}

func (c *ProductsController) GetProduct(_ context.Context, req *productsv1.GetProductRequest) (*productsv1.GetProductResponse, error) {
	return nil, nil
}

func (c *ProductsController) ListProducts(_ context.Context, req *productsv1.ListProductsRequest) (*productsv1.ListProductsResponse, error) {
	return nil, nil
}
func (c *ProductsController) UpdateProduct(_ context.Context, req *productsv1.UpdateProductRequest) (*productsv1.UpdateProductResponse, error) {
	return nil, nil
}
func (c *ProductsController) DeleteProduct(_ context.Context, req *productsv1.DeleteProductRequest) (*productsv1.DeleteProductResponse, error) {
	return nil, nil
}
