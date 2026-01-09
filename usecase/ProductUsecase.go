package usecase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUseCase struct {
	_productRepository repository.ProductRepository
}

func NewProductUseCase(productRepository repository.ProductRepository) ProductUseCase {
	return ProductUseCase{
		_productRepository: productRepository,
	}
}

func (pu *ProductUseCase) GetProducts() ([]model.Product, error){
	return pu._productRepository.GetProducts()
}
