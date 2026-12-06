package handler

import (
	"latihan-api/internal/model"
	"latihan-api/internal/model/entity"
	httpmodel "latihan-api/internal/model/http"
	"latihan-api/internal/usecase"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type DataHandler struct {
	usecase *usecase.DataUsecase
}

func NewDataHandler(usecase *usecase.DataUsecase) *DataHandler {
	return &DataHandler{usecase: usecase}
}

func (h *DataHandler) Register(c echo.Context) error {
	var req httpmodel.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	user, err := h.usecase.Register(c.Request().Context(), req.Name, req.Email, req.Password)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, httpmodel.RegisterResponse{
		Message: "success",
		Data: httpmodel.UserResponse{
			ID: user.ID,
			Name: user.Name,
			Email: user.Email,
		},
	})
}

func (h *DataHandler) Login(c echo.Context) error {
	var req httpmodel.LoginRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	token, err := h.usecase.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, httpmodel.LoginResponse{
		Message: "login success",
		Token: token,
	})
}

func (h *DataHandler) GetMenu(c echo.Context) error {
	category := c.QueryParam("category")

	menus, err := h.usecase.GetMenu(c.Request().Context(), category)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, menus)
}

func (h *DataHandler) GetMenuByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return model.ErrInvalidInput
	}

	menu, err := h.usecase.GetMenuByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, menu)
}

func getUserID(c echo.Context) (int, error) {
	uid, ok := c.Get("user_id").(int)
	if !ok || uid <= 0 {
		return 0, model.ErrUnauthorized
	}
	return uid, nil
}

func (h *DataHandler) GetCartByUserID(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	carts, err := h.usecase.GetCartByUserID(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	items := make([]httpmodel.CartItem, 0, len(carts))
	total := 0
	for _, item := range carts {
		subtotal := item.Menu.Price * item.Quantity
		total += subtotal
		items = append(items, httpmodel.CartItem{
			CartID: item.ID,
			MenuID: item.MenuID,
			Name: item.Menu.Name,
			Price: item.Menu.Price,
			Quantity: item.Quantity,
			SubTotal: subtotal,
		})
	}
	return c.JSON(http.StatusOK, httpmodel.GetCartResponse{
		Items: items,
		TotalPrice: total,
	})
}

func (h *DataHandler) AddCart(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	var req httpmodel.CreateCartRequest
	if err := c.Bind(&req); err != nil {
		return model.ErrInvalidInput
	}

	err = h.usecase.AddCart(c.Request().Context(), &entity.Cart{
		UserID: userID,
		MenuID: req.MenuID,
		Quantity: req.Quantity,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, httpmodel.CreateCartResponse{
		Message: "success add menu to cart",
	})
}

func (h *DataHandler) DeleteCart(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	cartID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return model.ErrInvalidInput
	}
	if err := h.usecase.DeleteCart(c.Request().Context(), userID, cartID); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, httpmodel.DeleteCartResponse{
		Message: "success remove item from cart",
	})
}

func (h *DataHandler) GetOrders(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	orders, err := h.usecase.GetOrders(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	res := []httpmodel.OrderResponse{}
	for _, ord := range orders {
		items := []httpmodel.OrderItemResponse{}
		for _, itm := range ord.Items {
			items = append(items, httpmodel.OrderItemResponse{
				MenuID: itm.MenuID,
				Name: itm.Menu.Name,
				Price: itm.Price,
				Quantity: itm.Quantity,
			})
		}
		res = append(res, httpmodel.OrderResponse{
			ID: ord.ID,
			TotalPrice: ord.TotalPrice,
			CreatedAt: ord.CreatedAt,
			Items: items,
		})
	}
	
	return c.JSON(http.StatusOK, res)
}
func (h *DataHandler) CreateOrder(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}

	order, err := h.usecase.CreateOrder(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, httpmodel.CreateOrderResponse{
		Message: "order created successfully",
		OrderID: order.ID,
		TotalPrice: order.TotalPrice,
	})
}
// func (h *DataHandler)