package controller

import (
	"fmt"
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

