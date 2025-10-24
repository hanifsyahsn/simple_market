package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Store interface {
	Querier
	OrderTx(ctx context.Context, arg OrderTxParams) (OrderTxResult, error)
}

type SQLStore struct {
	*Queries
	db *sql.DB
}

func NewStore(db *sql.DB) Store {
	return &SQLStore{db: db, Queries: New(db)}
}

func (store *SQLStore) execTx(ctx context.Context, fn func(queries *Queries) error) error {
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	q := New(tx)
	err = fn(q)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx error %v, rb error %v", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}

type OrderTxParams struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
	BuyerID   int64 `json:"buyer_id"`
}

type OrderTxResult struct {
	OrderID   int64     `json:"id"`
	Product   Product   `json:"product"`
	BuyerID   int64     `json:"buyer_id"`
	Quantity  int64     `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
}

func (store *SQLStore) OrderTx(ctx context.Context, arg OrderTxParams) (OrderTxResult, error) {
	var result OrderTxResult

	err := store.execTx(ctx, func(queries *Queries) error {
		var err error

		product, err := queries.GetProductForUpdate(ctx, arg.ProductID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("product is not found")
			}
			return err
		}

		if product.Stocks <= 0 {
			return fmt.Errorf("OUT_OF_STOCK")
		}

		createOrderParams := CreateOrderParams{
			ProductID: product.ID,
			Quantity:  arg.Quantity,
			BuyerID:   arg.BuyerID,
		}

		order, err := queries.CreateOrder(ctx, createOrderParams)
		if err != nil {
			return err
		}

		updateProductParams := UpdateProductParams{
			ID:     arg.ProductID,
			Stocks: product.Stocks - arg.Quantity,
		}

		err = queries.UpdateProduct(ctx, updateProductParams)
		if err != nil {
			return err
		}

		result.OrderID = order.ID
		result.Product = product
		result.BuyerID = order.BuyerID
		result.Quantity = order.Quantity
		result.CreatedAt = order.CreatedAt

		return nil
	})

	return result, err
}
