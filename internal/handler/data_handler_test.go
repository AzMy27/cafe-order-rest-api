package handler_test

import (
	"context"
	"latihan-api/internal/model/entity"

	"github.com/stretchr/testify/mock"

	"bytes" 
	"encoding/json" 
	"net/http" 
	"net/http/httptest" 
	"testing" 
	"latihan-api/internal/handler" 
	"latihan-api/internal/middleware" 
	"latihan-api/internal/model"
	httpmodel "latihan-api/internal/model/http" 
	"latihan-api/internal/usecase" 
	"github.com/labstack/echo/v4" 
	"github.com/sirupsen/logrus" 
	"github.com/stretchr/testify/assert"
)

type MockDataRepo struct {
	mock.Mock
}

func (m *MockDataRepo) CreateUser(ctx context.Context, user *entity.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *MockDataRepo) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *MockDataRepo) GetMenu(ctx context.Context, category string) ([]entity.Menu, error) {
	args := m.Called(ctx, category)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.Menu), args.Error(1)
}

func (m *MockDataRepo) GetMenuByID(ctx context.Context, id int) (*entity.Menu, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Menu), args.Error(1)
}

func (m *MockDataRepo) GetCartByUserID(ctx context.Context, userID int) ([]entity.Cart, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.Cart), args.Error(1)
}

func (m *MockDataRepo) AddCart(ctx context.Context, cart *entity.Cart) error {
	return m.Called(ctx, cart).Error(0)
}

func (m *MockDataRepo) GetCartByUserAndMenu(ctx context.Context, userID, menuID int) (*entity.Cart, error) {
	args := m.Called(ctx, userID, menuID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Cart), args.Error(1)
}

func (m *MockDataRepo) GetCartByID(ctx context.Context, cartID int) (*entity.Cart, error) {
	args := m.Called(ctx, cartID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Cart), args.Error(1)
}

func (m *MockDataRepo) UpdateCartQuantity(ctx context.Context, cartId, quantity int) error {
	return m.Called(ctx, cartId, quantity).Error(0)
}

func (m *MockDataRepo) DeleteCart(ctx context.Context, cartID int) error {
	return m.Called(ctx, cartID).Error(0)
}

func (m *MockDataRepo) GetOrderByUserID(ctx context.Context, userID int) ([]entity.Order, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.Order), args.Error(1)
}

func (m *MockDataRepo) CreateOrderFromCart(ctx context.Context, userID int) (*entity.Order, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Order), args.Error(1)
}

func setupTestServer(mockRepo *MockDataRepo) (*echo.Echo, *handler.DataHandler) {
	logger := logrus.New()
	uc := usecase.NewDataUsecase(mockRepo)
	h := handler.NewDataHandler(uc)

	e := echo.New()
	e.HTTPErrorHandler = middleware.NewHTTPErrorHandler(logger)
	return e, h
}

func TestGetMenuByID_Success(t *testing.T) {
	mockRepo := new(MockDataRepo)
	e, h := setupTestServer(mockRepo)

	expectedMenu := &entity.Menu{ID: 1, Name: "Kopi Susu", Category: "coffee", Price: 22000, Stock: 10}
	mockRepo.On("GetMenuByID", mock.Anything, 1).Return(expectedMenu, nil)

	req := httptest.NewRequest(http.MethodGet, "/menus/1", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/menus/:id")
	c.SetParamNames("id")
	c.SetParamValues("1")

	err := h.GetMenuByID(c)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	var body entity.Menu
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	assert.Equal(t, "Kopi Susu", body.Name)
	mockRepo.AssertExpectations(t)
}

func TestGetMenuByID_NotFound(t *testing.T) {
	mockRepo := new(MockDataRepo)
	e, h := setupTestServer(mockRepo)
	e.GET("/menus/:id", h.GetMenuByID)

	mockRepo.On("GetMenuByID", mock.Anything, 99).Return(nil, model.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/menus/99", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	mockRepo.AssertExpectations(t)
}

func TestRegister_InvalidJSON(t *testing.T) {
	mockRepo := new(MockDataRepo)
	e, h := setupTestServer(mockRepo)
	e.POST("/users/register", h.Register)

	payload := bytes.NewBufferString(`{"name":"","email":"bukan-email","password":"123"}`)
	req := httptest.NewRequest(http.MethodPost, "/users/register", payload)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp httpmodel.ErrorResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &errResp)
	assert.Equal(t, "invalid input", errResp.Message)
}