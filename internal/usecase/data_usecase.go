package usecase

import (
	"context"
	"errors"
	"fmt"
	"latihan-api/internal/model"
	"latihan-api/internal/model/entity"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type DataRepository interface {
	CreateUser(ctx context.Context, user *entity.User) error
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	GetMenu(ctx context.Context, category string) ([]entity.Menu, error)
	GetMenuByID(ctx context.Context, id int) (*entity.Menu, error)
	GetCartByUserID(ctx context.Context, userID int) ([]entity.Cart, error)
	AddCart(ctx context.Context, cart *entity.Cart) error
	GetCartByUserAndMenu(ctx context.Context, userID, menuID int) (*entity.Cart, error)
	GetCartByID(ctx context.Context, cartID int) (*entity.Cart, error)
	UpdateCartQuantity(ctx context.Context, cartId, quantity int) error
	DeleteCart(ctx context.Context, cartID int) error
	GetOrderByUserID(ctx context.Context, userID int) ([]entity.Order, error)
	CreateOrderFromCart(ctx context.Context, userID int) (*entity.Order, error)
}

type DataUsecase struct {
	repo DataRepository
}

func NewDataUsecase(repo DataRepository) *DataUsecase {
	return &DataUsecase{repo: repo}
}

func (u *DataUsecase) Register(ctx context.Context, name, email, password string) (*entity.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	if name == "" || email == "" || len(password) < 6 {
		return nil, model.ErrInvalidInput
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, model.ErrInvalidInput
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Name: name,
		Email: email,
		Password: string(hashed),
	}
	if err := u.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	} 

	return user, nil
}

func (u *DataUsecase) Login(ctx context.Context, email, password string) (string, error) {
	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	if email == "" || password == "" {
		return "", model.ErrInvalidInput
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", model.ErrInvalidInput
	}

	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "", model.ErrInvalidCredential
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", model.ErrInvalidCredential
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}
	return token, nil
}

func (u *DataUsecase) GetMenu(ctx context.Context, category string) ([]entity.Menu, error) {
	return u.repo.GetMenu(ctx, strings.TrimSpace(category))
}

func (u *DataUsecase) GetMenuByID(ctx context.Context, id int) (*entity.Menu, error) {
	if id <= 0 {
		return nil, model.ErrInvalidInput
	}
	return u.repo.GetMenuByID(ctx, id)
}

func (u *DataUsecase) GetCartByUserID(ctx context.Context, userID int) ([]entity.Cart, error) {
	if userID <= 0 {
		return nil, model.ErrUnauthorized
	}
	return u.repo.GetCartByUserID(ctx, userID)
}

func (u *DataUsecase) AddCart(ctx context.Context, cart *entity.Cart) error {
	if cart.MenuID <= 0 || cart.Quantity <= 0{
		return model.ErrInvalidInput
	}

	menu, err := u.repo.GetMenuByID(ctx, cart.MenuID)
	if err != nil {
		return err
	}

	existing, err := u.repo.GetCartByUserAndMenu(ctx, cart.UserID, cart.MenuID)
	if err == nil {
		newQty := existing.Quantity + cart.Quantity
		if newQty > menu.Stock {
			return fmt.Errorf("%w: insufficieint stock", model.ErrInvalidInput)
		}
		return  u.repo.UpdateCartQuantity(ctx, existing.ID, newQty)
	}
	if !errors.Is(err, model.ErrNotFound) {
		return err
	}
	if cart.Quantity > menu.Stock {
		return fmt.Errorf("%w: insufficient stock", model.ErrInvalidInput)
	}

	return u.repo.AddCart(ctx, cart)
}

func (u *DataUsecase) DeleteCart(ctx context.Context, userID, cartID int) error {
	cart, err := u.repo.GetCartByID(ctx, cartID)
	if err != nil {
		return err
	}
	if cart.UserID != userID {
		return model.ErrForbidden
	}
	if cartID <= 0 {
		return model.ErrInvalidInput
	}

	return u.repo.DeleteCart(ctx, cartID) 
} 

func (u *DataUsecase) GetOrders(ctx context.Context, userID int) ([]entity.Order, error) {
	return u.repo.GetOrderByUserID(ctx, userID)
}

func (u *DataUsecase) CreateOrder(ctx context.Context, userID int) (*entity.Order, error) {
	if userID <= 0 {
		return nil, model.ErrUnauthorized
	}
	return u.repo.CreateOrderFromCart(ctx, userID)
}