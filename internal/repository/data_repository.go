package repository

import (
	"context"
	"errors"
	"fmt"
	"latihan-api/internal/model"
	"latihan-api/internal/model/entity"

	"gorm.io/gorm"
)

type DataRepository struct {
	db *gorm.DB
}

func NewDataRepository(db *gorm.DB) *DataRepository {
	return &DataRepository{db: db}
}

// User
func (r *DataRepository) CreateUser(ctx context.Context, user *entity.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return fmt.Errorf("%w: email already registered", model.ErrInvalidInput)
		}
		return err
	}
	return nil
}

func (r *DataRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
} 

// Menu
func (r *DataRepository) GetMenu(ctx context.Context, category string) ([]entity.Menu, error) {
	var menus []entity.Menu
	query := r.db.WithContext(ctx).Order("id asc")
	if category != "" {
		query = query.Where("category = ?",  category)
	}
	if err := query.Find(&menus).Error; err != nil {
		return nil, err
	}
	return menus, nil
}

func (r *DataRepository) GetMenuByID(ctx context.Context, id int) (*entity.Menu, error) {
	var menu entity.Menu
	if err := r.db.WithContext(ctx).First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &menu, nil
}

// Cart
func (r *DataRepository) GetCartByUserID(ctx context.Context, userID int) ([]entity.Cart, error) {
	var carts []entity.Cart
	if err := r.db.WithContext(ctx).Preload("Menu").Where("user_id = ?", userID).Find(&carts).Error; err != nil {
		return nil, err
	}
	return carts, nil
}

func (r *DataRepository) AddCart(ctx context.Context, cart *entity.Cart) error {
	return r.db.WithContext(ctx).Create(cart).Error
}

func (r *DataRepository) GetCartByUserAndMenu(ctx context.Context, userID, menuID int) (*entity.Cart, error) {
	var cart entity.Cart
	if err := r.db.WithContext(ctx).Where("user_id = ? and menu_id = ?", userID, menuID).First(&cart).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &cart, nil
} 

func (r *DataRepository) GetCartByID(ctx context.Context, cartID int) (*entity.Cart, error) {
	var cart entity.Cart
	if err := r.db.WithContext(ctx).First(&cart, cartID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	return &cart, nil
}

func (r *DataRepository) UpdateCartQuantity(ctx context.Context, cartId, quantity int) error {
	return r.db.WithContext(ctx).Model(&entity.Cart{}).Where("id = ?", cartId).Update("quantity", quantity).Error
}

func (r *DataRepository) DeleteCart(ctx context.Context, cartID int) error {
	return r.db.WithContext(ctx).Delete(&entity.Cart{}, cartID).Error
}

// Order
func (r *DataRepository) GetOrderByUserID(ctx context.Context, userID int) ([]entity.Order, error) {
	var orders []entity.Order
	if err := r.db.WithContext(ctx).Preload("Items.Menu").Where("user_id = ?", userID).Order("id asc").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *DataRepository) CreateOrderFromCart(ctx context.Context, userID int) (*entity.Order, error) {
	var order entity.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var carts []entity.Cart
		if err := tx.Preload("Menu").Where("user_id = ?", userID).Find(&carts).Error; err != nil {
			return err
		}
		if len(carts) == 0 {
			return fmt.Errorf("%w: cart is empty", model.ErrInvalidInput)
		}
		
		var total int
		for _, c := range carts {
			if c.Menu.Stock < c.Quantity {
				return fmt.Errorf("%w: insufficient stock for %s", model.ErrInvalidInput, c.Menu.Name)
			}
			if err := tx.Model(&entity.Menu{}).Where("id = ?", c.MenuID).Update("stock", c.Menu.Stock-c.Quantity).Error; err != nil {
				return err
			}
			total += c.Menu.Price * c.Quantity
		}

		order = entity.Order{UserID: userID, TotalPrice: total}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		items := make([]entity.OrderItem, 0, len(carts))
		for _, c := range carts {
			items = append(items, entity.OrderItem{
				OrderID: order.ID,
				MenuID: c.MenuID,
				Quantity: c.Quantity,
				Price: c.Menu.Price,
			})
		}

		if err := tx.Create(&items).Error; err != nil {
			return  err
		}
		return tx.Where("user_id = ?", userID).Delete(&entity.Cart{}).Error
	})
	if err != nil {
		return nil, err
	}
	return &order, nil
}