package usecase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUsecase struct {
	// Repository
	repository repository.ProductRepository
}

func NewProductUsecase(rep repository.ProductRepository) ProductUsecase {
	return ProductUsecase{
		repository: rep,
	}
}

func (pu *ProductUsecase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUsecase) CreatedProduct(product model.Product) (*model.Product, error) {

	productId, err := pu.repository.CreateProduct(product)
	if err != nil {
		return nil, err
	}

	product.ID = productId

	return &product, nil
}

func (pu *ProductUsecase) GetProductById(id_product int) (*model.Product, error) {

	product, err := pu.repository.GetProductById(id_product)
	if err != nil {
		return nil, err
	}
	
	return product, nil
}
