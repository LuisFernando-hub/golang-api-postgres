package usecase

import (
	"fmt"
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

func (pu *ProductUseCase) CreateProduct(product model.Product) (model.Product, error){
	productId, err := pu._productRepository.CreateProduct(product)
	if err != nil {
		fmt.Println(err)
		return model.Product{}, err
	}

	product.ID = productId

	return product, nil
} 

func (pu *ProductUseCase) GetProductById(product_id int) (*model.Product, error) {
	product, err := pu._productRepository.GetProductById(product_id)

	if err != nil {
		return nil, err
	}

	return product, nil
}