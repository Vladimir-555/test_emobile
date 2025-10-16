package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"emobile/handler"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter(db *sql.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()

	r.POST("/subscriptions", handler.CreateSubscription(db))
	r.GET("/subscriptions", handler.GetAllSubscriptions(db))
	r.GET("/subscriptions/:id", handler.GetSubscriptionByID(db))
	r.PUT("/subscriptions/:id", handler.UpdateSubscription(db))
	r.DELETE("/subscriptions/:id", handler.DeleteSubscription(db))
	r.GET("/subscriptions/total", handler.GetTotalAmount(db))

	return r
}

func TestCreateSubscription(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	req := handler.CreateSubscriptionRequest{
		ServiceName: "Netflix",
		Price:       999,
		UserID:      "user123",
		StartDate:   "10-2025",
		EndDate:     "",
	}
	body, _ := json.Marshal(req)

	mock.ExpectQuery("INSERT INTO subscription").
		WithArgs(req.ServiceName, req.Price, req.UserID, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	router := setupRouter(db)
	reqHTTP := httptest.NewRequest("POST", "/subscriptions", bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, reqHTTP)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result handler.Subscription
	err = json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Netflix", result.ServiceName)
	assert.Equal(t, 999, result.Price)
	assert.Equal(t, "user123", result.UserID)
	assert.Equal(t, 1, result.ID)
}

func TestGetAllSubscriptions(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_date", "end_date"}).
		AddRow(1, "Netflix", 999, "user123", "2025-10-01", nil)

	mock.ExpectQuery("SELECT id, service_name, price, user_id, start_date, end_date FROM subscription").
		WillReturnRows(rows)

	router := setupRouter(db)
	req := httptest.NewRequest("GET", "/subscriptions", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []handler.Subscription
	err = json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Netflix", result[0].ServiceName)
}

func TestGetSubscriptionByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	row := sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_date", "end_date"}).
		AddRow(1, "Netflix", 999, "user123", "2025-10-01", nil)

	mock.ExpectQuery("SELECT .* FROM subscription WHERE id =").
		WithArgs(sqlmock.AnyArg()).
		WillReturnRows(row)

	router := setupRouter(db)
	req := httptest.NewRequest("GET", "/subscriptions/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result handler.Subscription
	err = json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Netflix", result.ServiceName)
	assert.Equal(t, 1, result.ID)
}

func TestUpdateSubscription(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	req := handler.UpdateSubscriptionRequest{
		ServiceName: "Netflix Premium",
		Price:       1299,
		UserID:      "user123",
		StartDate:   "10-2025",
		EndDate:     "",
	}
	body, _ := json.Marshal(req)

	mock.ExpectExec("UPDATE subscription SET").
		WithArgs(req.ServiceName, req.Price, req.UserID, sqlmock.AnyArg(), sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	router := setupRouter(db)
	reqHTTP := httptest.NewRequest("PUT", "/subscriptions/1", bytes.NewReader(body))
	reqHTTP.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, reqHTTP)

	assert.Equal(t, http.StatusOK, w.Code)

	var result handler.Subscription
	err = json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, "Netflix Premium", result.ServiceName)
	assert.Equal(t, 1299, result.Price)
	assert.Equal(t, "user123", result.UserID)
	assert.Equal(t, 1, result.ID)
}

func TestDeleteSubscription(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mock.ExpectExec("DELETE FROM subscription WHERE id =").
		WithArgs(sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	router := setupRouter(db)
	req := httptest.NewRequest("DELETE", "/subscriptions/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestGetTotalAmount(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(price\\), 0\\) FROM subscription").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(1998))

	router := setupRouter(db)
	req := httptest.NewRequest("GET", "/subscriptions/total?start_date=10-2025&end_date=12-2025", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result map[string]int
	err = json.Unmarshal(w.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, 1998, result["total"])
}
