package controller

import (
	"fmt"
	"go-api/model"
	"go-api/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type productController struct {
	_productUseCase usecase.ProductUseCase
}

func NewProductController(productUseCase usecase.ProductUseCase) productController {
	return productController{
		_productUseCase: productUseCase,
	}
}

func (p *productController) GetProducts(ctx *gin.Context) {
	products, err := p._productUseCase.GetProducts()

	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, err)
	}

	ctx.JSON(http.StatusOK, products)
}

func (p *productController) CreateProduct(ctx *gin.Context) {
	var product model.Product
	
	err := ctx.BindJSON(&product)
	
	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	productInsert, err := p._productUseCase.CreateProduct(product)
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, productInsert)


}