package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	mockdb "github.com/hanifsyahsn/simple_market/db/mock"
	db "github.com/hanifsyahsn/simple_market/db/sqlc"
	"github.com/hanifsyahsn/simple_market/util"
	"github.com/stretchr/testify/require"
)

func TestGetOrderAPI(t *testing.T) {

	order := db.Order{
		ID:        1,
		Quantity:  10,
		ProductID: 1,
		BuyerID:   1,
	}

	product := db.Product{
		ID:          1,
		Stocks:      100,
		ProductName: "Test_Figure",
	}

	orderResponse := getOrderResponse{
		ID:       1,
		BuyerID:  order.BuyerID,
		Product:  product,
		Quantity: order.Quantity,
	}

	testCases := []struct {
		name          string
		orderID       int64
		buildStub     func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse)
	}{
		{
			name:    "success",
			orderID: order.ID,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().GetOrder(gomock.Any(), order.ID).Times(1).Return(order, nil)
				store.EXPECT().GetProduct(gomock.Any(), order.ProductID).Times(1).Return(product, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusOK, recorder.Code)
				checkGetOrderMatchingResponse(t, recorder.Body, expected)
			},
		},
		{
			name:    "failedToBindURI",
			orderID: 0,
			buildStub: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusBadRequest, recorder.Code)
			},
		},
		{
			name:    "orderNotfound",
			orderID: order.ID,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().GetOrder(gomock.Any(), order.ID).Times(1).Return(db.Order{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusNotFound, recorder.Code)
				checkError(t, recorder.Body, "Order not found")
			},
		},
		{
			name:    "internalServerError",
			orderID: order.ID,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().GetOrder(gomock.Any(), order.ID).Times(1).Return(db.Order{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
		{
			name:    "productNotFound",
			orderID: order.ID,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().GetOrder(gomock.Any(), order.ID).Times(1).Return(order, nil)
				store.EXPECT().GetProduct(gomock.Any(), order.ProductID).Times(1).Return(db.Product{}, sql.ErrNoRows)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusNotFound, recorder.Code)
				checkError(t, recorder.Body, "Product not found")
			},
		},
		{
			name:    "internalServerError",
			orderID: order.ID,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().GetOrder(gomock.Any(), order.ID).Times(1).Return(order, nil)
				store.EXPECT().GetProduct(gomock.Any(), order.ProductID).Times(1).Return(db.Product{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected getOrderResponse) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config, err := util.LoadConfig("..")
			require.NoError(t, err)
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			server := NewServer(store, config)

			recorder := httptest.NewRecorder()

			testCase.buildStub(store)

			url := fmt.Sprintf("/orders/%d", testCase.orderID)
			req, err := http.NewRequest(http.MethodGet, url, nil)
			require.NoError(t, err)

			server.router.ServeHTTP(recorder, req)
			testCase.checkResponse(t, recorder, orderResponse)
		})
	}
}

func TestCreateOrderAPI(t *testing.T) {

	product := db.Product{
		ID:          1,
		ProductName: "Test Product",
		Stocks:      100,
	}

	requestBody := createOrderParams{
		ProductID: 1,
		Quantity:  10,
		BuyerID:   1,
	}
	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	invalidRequestBody := requestBody
	invalidRequestBody.ProductID = 0
	invalidBody, err := json.Marshal(invalidRequestBody)
	require.NoError(t, err)

	arg := db.OrderTxParams{
		ProductID: requestBody.ProductID,
		Quantity:  requestBody.Quantity,
		BuyerID:   requestBody.BuyerID,
	}

	result := db.OrderTxResult{
		OrderID:  1,
		Product:  product,
		Quantity: requestBody.Quantity,
		BuyerID:  requestBody.BuyerID,
	}

	testCases := []struct {
		name          string
		body          []byte
		buildStub     func(store *mockdb.MockStore)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder, expected db.OrderTxResult)
		expResult     db.OrderTxResult
	}{
		{
			name: "success",
			body: body,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().OrderTx(gomock.Any(), gomock.Eq(arg)).Times(1).Return(result, nil)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected db.OrderTxResult) {
				require.Equal(t, http.StatusCreated, recorder.Code)
				checkCreateOrderMatchingResponse(t, recorder.Body, expected)
			},
			expResult: result,
		},
		{
			name: "failedBindJSON",
			body: invalidBody,
			buildStub: func(store *mockdb.MockStore) {
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected db.OrderTxResult) {
				require.Equal(t, http.StatusBadRequest, recorder.Code)
			},
			expResult: db.OrderTxResult{},
		},
		{
			name: "internalServerError",
			body: body,
			buildStub: func(store *mockdb.MockStore) {
				store.EXPECT().OrderTx(gomock.Any(), gomock.Eq(arg)).Times(1).Return(db.OrderTxResult{}, sql.ErrConnDone)
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder, expected db.OrderTxResult) {
				require.Equal(t, http.StatusInternalServerError, recorder.Code)
			},
			expResult: db.OrderTxResult{},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config, err := util.LoadConfig("..")
			require.NoError(t, err)
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			server := NewServer(store, config)

			recorder := httptest.NewRecorder()

			testCase.buildStub(store)

			url := "/orders"
			request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(testCase.body))
			require.NoError(t, err)

			server.router.ServeHTTP(recorder, request)
			testCase.checkResponse(t, recorder, testCase.expResult)
		})
	}

}

func checkGetOrderMatchingResponse(t *testing.T, got *bytes.Buffer, want getOrderResponse) {
	data, err := io.ReadAll(got)
	require.NoError(t, err)

	var gotResponse getOrderResponse
	err = json.Unmarshal(data, &gotResponse)
	require.NoError(t, err)
	require.Equal(t, want.ID, gotResponse.ID)
	require.Equal(t, want.Quantity, gotResponse.Quantity)
	require.Equal(t, want.Product.ProductName, gotResponse.Product.ProductName)
	require.Equal(t, want.Product.ID, gotResponse.Product.ID)
	require.Equal(t, want.BuyerID, gotResponse.BuyerID)
	require.Equal(t, want.CreatedAt, gotResponse.CreatedAt)
}

func checkError(t *testing.T, got *bytes.Buffer, error string) {
	data, err := io.ReadAll(got)
	require.NoError(t, err)

	var gotResponse map[string]string
	err = json.Unmarshal(data, &gotResponse)
	require.NoError(t, err)
	require.Equal(t, gotResponse["error"], error)
}

func checkCreateOrderMatchingResponse(t *testing.T, got *bytes.Buffer, want db.OrderTxResult) {
	data, err := io.ReadAll(got)
	require.NoError(t, err)

	var gotResponse db.OrderTxResult
	err = json.Unmarshal(data, &gotResponse)
	require.NoError(t, err)
	require.Equal(t, want.OrderID, gotResponse.OrderID)
	require.Equal(t, want.Quantity, gotResponse.Quantity)
	require.Equal(t, want.Product.ProductName, gotResponse.Product.ProductName)
	require.Equal(t, want.Product.ID, gotResponse.Product.ID)
	require.Equal(t, want.BuyerID, gotResponse.BuyerID)
	require.Equal(t, want.CreatedAt, gotResponse.CreatedAt)
}
