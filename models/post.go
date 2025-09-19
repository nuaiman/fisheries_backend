package models

import (
	"database/sql"
	"errors"
	"rentx/db"
)

// Post represents a post with optional images
type Post struct {
	Id          int64    `json:"id"`
	UserId      int64    `json:"userId"`
	CategoryId  int64    `json:"categoryId" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Price       float64  `json:"price" binding:"required"`
	PriceType   string   `json:"priceType"`
	Height      float64  `json:"height"`
	Width       float64  `json:"width"`
	Depth       float64  `json:"depth"`
	Weight      float64  `json:"weight"`
	Color       string   `json:"color"`
	ImageUrls   []string `json:"imageUrls"`
}

// Save inserts a new post along with images
func (p *Post) Save() error {
	res, err := db.DB.Exec(`
		INSERT INTO posts 
		(userId, categoryId, name, description, price, priceType, height, width, depth, weight, color)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.UserId, p.CategoryId, p.Name, p.Description,
		p.Price, p.PriceType, p.Height, p.Width, p.Depth, p.Weight, p.Color,
	)
	if err != nil {
		return err
	}

	p.Id, _ = res.LastInsertId()

	if len(p.ImageUrls) > 0 {
		tx, err := db.DB.Begin()
		if err != nil {
			return err
		}

		stmt, err := tx.Prepare(`
			INSERT INTO post_images (postId, imageUrl, position) VALUES (?, ?, ?)`)
		if err != nil {
			tx.Rollback()
			return err
		}
		defer stmt.Close()

		for i, url := range p.ImageUrls {
			if url == "" {
				continue
			}
			if _, err := stmt.Exec(p.Id, url, i); err != nil {
				tx.Rollback()
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}

	return nil
}

// Update updates a post (owner or admin)
func (p *Post) Update(userId int64, userRole string) error {
	query := `
    UPDATE posts SET categoryId=?, name=?, description=?, price=?, priceType=?, height=?, width=?, depth=?, weight=?, color=?
    WHERE id=?`
	args := []interface{}{
		p.CategoryId, p.Name, p.Description, p.Price, p.PriceType,
		p.Height, p.Width, p.Depth, p.Weight, p.Color, p.Id,
	}

	if userRole != "admin" && userRole != "superadmin" {
		query += " AND userId=?"
		args = append(args, userId)
	}

	res, err := db.DB.Exec(query, args...)
	if err != nil {
		return err
	}

	ra, _ := res.RowsAffected()
	if ra == 0 {
		return errors.New("unauthorized or post not found")
	}

	// Delete old images
	if _, err := db.DB.Exec("DELETE FROM post_images WHERE postId=?", p.Id); err != nil {
		return err
	}

	// Insert new images
	if len(p.ImageUrls) > 0 {
		tx, err := db.DB.Begin()
		if err != nil {
			return err
		}

		stmt, err := tx.Prepare("INSERT INTO post_images (postId, imageUrl, position) VALUES (?, ?, ?)")
		if err != nil {
			tx.Rollback()
			return err
		}
		defer stmt.Close()

		for i, url := range p.ImageUrls {
			if url == "" {
				continue
			}
			if _, err := stmt.Exec(p.Id, url, i); err != nil {
				tx.Rollback()
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}

	return nil
}

// Delete removes a post
func (p *Post) Delete(userId int64, userRole string) error {
	query := "DELETE FROM posts WHERE id=?"
	args := []interface{}{p.Id}
	if userRole != "admin" && userRole != "superadmin" {
		query += " AND userId=?"
		args = append(args, userId)
	}

	res, err := db.DB.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("unauthorized or post not found")
	}

	return nil
}

// GetPostByID fetches a post with images
func GetPostByID(id int64) (*Post, error) {
	row := db.DB.QueryRow(`
		SELECT id, userId, categoryId, name, description, price, priceType, height, width, depth, weight, color
		FROM posts WHERE id=?`, id)

	var p Post
	if err := row.Scan(&p.Id, &p.UserId, &p.CategoryId, &p.Name, &p.Description, &p.Price,
		&p.PriceType, &p.Height, &p.Width, &p.Depth, &p.Weight, &p.Color); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	// Fetch images
	imageRows, err := db.DB.Query(`SELECT imageUrl FROM post_images WHERE postId=? ORDER BY position ASC`, p.Id)
	if err != nil {
		return nil, err
	}
	defer imageRows.Close()

	p.ImageUrls = []string{}
	for imageRows.Next() {
		var url string
		if err := imageRows.Scan(&url); err != nil {
			return nil, err
		}
		p.ImageUrls = append(p.ImageUrls, url)
	}

	return &p, nil
}

// ListPosts fetches all posts with images
func ListPosts() ([]Post, error) {
	rows, err := db.DB.Query(`
		SELECT id, userId, categoryId, name, description, price, priceType, height, width, depth, weight, color
		FROM posts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := []Post{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.Id, &p.UserId, &p.CategoryId, &p.Name, &p.Description,
			&p.Price, &p.PriceType, &p.Height, &p.Width, &p.Depth, &p.Weight, &p.Color); err != nil {
			return nil, err
		}

		// Fetch images
		imageRows, err := db.DB.Query(`SELECT imageUrl FROM post_images WHERE postId=? ORDER BY position ASC`, p.Id)
		if err != nil {
			return nil, err
		}

		p.ImageUrls = []string{}
		for imageRows.Next() {
			var url string
			if err := imageRows.Scan(&url); err != nil {
				imageRows.Close()
				return nil, err
			}
			p.ImageUrls = append(p.ImageUrls, url)
		}
		imageRows.Close()

		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
