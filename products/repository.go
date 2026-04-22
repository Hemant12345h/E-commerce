package products

import (
	"database/sql"
	"log"
	"time"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) AddProduct(product Product) error {

	//  ensure time is set
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}
	if product.UpdatedAt.IsZero() {
		product.UpdatedAt = time.Now()
	}

	query := `
	INSERT INTO products (name, description, price, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.DB.Exec(query,
		product.Name,
		product.Description,
		product.Price,
		product.CreatedAt,
		product.UpdatedAt,
	)

	if err != nil {
		log.Println("DB ERROR:", err) 
		return err
	}

	return nil
}

//update products
func (r *Repository) UpdateProduct(id int, product Product) error {

	query := `
	UPDATE products
	SET name=$1, description=$2, price=$3, updated_at=$4
	WHERE id=$5
	`

	_, err := r.DB.Exec(query,
		product.Name,
		product.Description,
		product.Price,
		product.UpdatedAt,
		id,
	)

	return err
}

//to see all products list
func (r *Repository) GetAllProducts() ([]Product, error) {

	query := `SELECT id, name, description, price, created_at, updated_at FROM products`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product

		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Description,
			&p.Price,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		products = append(products, p)
	}

	return products, nil
}
func (r *Repository) DeleteProduct(id int) error {

	query := `DELETE FROM products WHERE id=$1`
	_, err := r.DB.Exec(query, id)

	return err
}
