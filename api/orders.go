package api

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
)

type createOrderParams struct {
	ProductID int64 `json:"product_id" binding:"required,gt=0"`
	Quantity  int64 `json:"quantity" binding:"required,gt=0"`
	BuyerID   int64 `json:"buyer_id" binding:"required,gt=0"`
}

func (server *Server) createOrder(c *gin.Context) {
	var order createOrderParams

	err := c.BindJSON(&order)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	arg := db.OrderTxParams{
		ProductID: order.ProductID,
		Quantity:  order.Quantity,
		BuyerID:   order.BuyerID,
	}

	result, err := server.store.OrderTx(c, arg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

type getOrderParams struct {
	ID int64 `uri:"id" binding:"required,gt=0"`
}

type getOrderResponse struct {
	ID        int64      `json:"id"`
	BuyerID   int64      `json:"buyer_id"`
	Product   db.Product `json:"product"`
	Quantity  int64      `json:"quantity"`
	CreatedAt time.Time  `json:"created_at"`
}

func (server *Server) getOrder(c *gin.Context) {
	var params getOrderParams
	err := c.ShouldBindUri(&params)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderData, err := server.store.GetOrder(c, params.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	product, err := server.store.GetProduct(c, orderData.ProductID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := getOrderResponse{
		ID:        orderData.ID,
		BuyerID:   orderData.BuyerID,
		Product:   product,
		Quantity:  orderData.Quantity,
		CreatedAt: orderData.CreatedAt,
	}

	c.JSON(http.StatusOK, response)
}
