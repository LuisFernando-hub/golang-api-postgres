package controller

import (
	"fmt"
	"go-api/model"
	"go-api/usecase"
	"net/http"
	"strconv"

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

func (p *productController) GetProductById(ctx *gin.Context) {
	id := ctx.Param("productId")

	if id == "" {
		response := model.Response{
			Message: "Not found ID product",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	productId, err := strconv.Atoi(id)
	if err != nil {
		response := model.Response{
			Message: "Invalid request ID. A number is required",
		}
		ctx.JSON(http.StatusBadRequest, response)
		return
	}

	product, err := p._productUseCase.GetProductById(productId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	if product == nil {
		response := model.Response{
			Message: "Not found product",
		}
		ctx.JSON(http.StatusNotFound, response)
		return
	}

	ctx.JSON(http.StatusOK, product)
}