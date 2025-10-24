package db

import (
	"context"
	"strconv"
	"testing"

	"github.com/hanifsyahsn/simple_market/util"
	"github.com/stretchr/testify/require"
)

func TestOrderTx(t *testing.T) {
	store := NewStore(testDB)

	productCreated, err := store.CreateProduct(context.Background(), CreateProductParams{
		ProductName: "Figure_Test" + strconv.Itoa(int(util.RandomInt(1, 100))),
		Stocks:      100,
	})
	require.NoError(t, err)

	order := OrderTxParams{
		ProductID: productCreated.ID,
		Quantity:  10,
		BuyerID:   util.RandomInt(1, 100),
	}

	n := 500

	errs := make(chan error, n)
	results := make(chan OrderTxResult, n)

	for i := 0; i < n; i++ {
		go func() {
			result, err := store.OrderTx(context.Background(), order)
			errs <- err
			results <- result
		}()
	}

	existed := map[int64]bool{}
	for err := range errs {
		if err != nil {
			require.ErrorContains(t, err, "OUT_OF_STOCK")
			return
		}
		require.NoError(t, err)

		result := <-results

		require.Equal(t, result.Quantity, order.Quantity)
		require.Equal(t, result.Product.ProductName, productCreated.ProductName)
		require.Equal(t, result.BuyerID, order.BuyerID)

		productCreated.Stocks = productCreated.Stocks - result.Quantity
		require.NotContains(t, existed, productCreated.Stocks)
		require.NoError(t, err)
		existed[productCreated.Stocks] = true
	}
}
