package models

import (
	"errors"
	"rentx/db"
	"strconv"
)

type Order struct {
	Id       int64       `json:"id"`
	Customer string      `json:"customer" binding:"required"`
	Phone    string      `json:"phone" binding:"required"`
	Address  string      `json:"address" binding:"required"`
	Total    float64     `json:"total"`
	Status   string      `json:"status"`
	Items    []OrderItem `json:"items" binding:"required"`
}

type OrderItem struct {
	PostId   int64   `json:"postId" binding:"required"`
	Quantity int     `json:"quantity" binding:"required"`
	Price    float64 `json:"price"`
}

// SaveWithItems saves an order and all its items in a single transaction
func (o *Order) SaveWithItems() error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}

	total := 0.0
	// Validate posts and calculate total
	for i, item := range o.Items {
		var price float64
		row := tx.QueryRow("SELECT price FROM posts WHERE id=?", item.PostId)
		if err := row.Scan(&price); err != nil {
			tx.Rollback()
			return errors.New("post not found: id " + strconv.FormatInt(item.PostId, 10))
		}
		o.Items[i].Price = price
		total += price * float64(item.Quantity)
	}
	o.Total = total

	// default to pending if not set
	if o.Status == "" {
		o.Status = "pending"
	}

	// Insert order including status
	res, err := tx.Exec(
		"INSERT INTO orders (customer, phone, address, total, status) VALUES (?, ?, ?, ?, ?)",
		o.Customer, o.Phone, o.Address, o.Total, o.Status,
	)
	if err != nil {
		tx.Rollback()
		return err
	}
	orderId, _ := res.LastInsertId()
	o.Id = orderId

	// Insert items
	stmt, err := tx.Prepare("INSERT INTO order_items (orderId, postId, quantity, price) VALUES (?, ?, ?, ?)")
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, item := range o.Items {
		_, err := stmt.Exec(orderId, item.PostId, item.Quantity, item.Price)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

// Delete an order and its items
func (o *Order) DeleteWithItems() error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM order_items WHERE orderId=?", o.Id)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec("DELETE FROM orders WHERE id=?", o.Id)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Fetch an order and its items
func GetOrderWithItems(id int64) (*Order, error) {
	row := db.DB.QueryRow("SELECT id, customer, phone, address, total, status FROM orders WHERE id=?", id)
	var o Order
	if err := row.Scan(&o.Id, &o.Customer, &o.Phone, &o.Address, &o.Total, &o.Status); err != nil {
		return nil, errors.New("order not found")
	}

	items, _ := GetItemsByOrder(o.Id)
	o.Items = items
	return &o, nil
}

// List all orders
func ListOrders() ([]Order, error) {
	rows, err := db.DB.Query("SELECT id, customer, phone, address, total, status FROM orders")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.Id, &o.Customer, &o.Phone, &o.Address, &o.Total, &o.Status); err != nil {
			return nil, err
		}
		items, _ := GetItemsByOrder(o.Id)
		o.Items = items
		orders = append(orders, o)
	}
	return orders, nil
}

// GetItemsByOrder fetches items for a given order
func GetItemsByOrder(orderId int64) ([]OrderItem, error) {
	rows, err := db.DB.Query("SELECT postId, quantity, price FROM order_items WHERE orderId=?", orderId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []OrderItem{}
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.PostId, &item.Quantity, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// UpdateStatus updates the status of an order
func UpdateOrderStatus(orderId int64, status string) error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE orders SET status=? WHERE id=?", status, orderId)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
