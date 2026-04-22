package cart

import "database/sql"

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// CHECK EXISTING
func (r *Repository) GetCartItem(userID, productID int64) (*Cart, error) {

	query := `
	SELECT id, quantity, created_at, updated_at
	FROM cart
	WHERE user_id=$1 AND product_id=$2
	`

	row := r.DB.QueryRow(query, userID, productID)

	var c Cart

	err := row.Scan(
		&c.ID,
		&c.Quantity,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &c, err
}

// ADD CART
func (r *Repository) AddToCart(userID int64, c Cart) error {

	query := `
	INSERT INTO cart
	(user_id, product_id, quantity, created_at, updated_at)
	VALUES ($1,$2,$3,$4,$5)
	`

	_, err := r.DB.Exec(
		query,
		userID,
		c.ProductID,
		c.Quantity,
		c.CreatedAt,
		c.UpdatedAt,
	)

	return err
}

// UPDATE CART
func (r *Repository) UpdateCart(userID int64, c Cart) error {

	query := `
	UPDATE cart 
	SET quantity=$1, updated_at=$2
	WHERE id=$3 AND user_id=$4
	`

	_, err := r.DB.Exec(
		query,
		c.Quantity,
		c.UpdatedAt,
		c.ID,
		userID,
	)

	return err
}

// UPDATE EXISTING
func (r *Repository) UpdateCartQuantity(c Cart) error {

	query := `
	UPDATE cart
	SET quantity=$1, updated_at=$2
	WHERE id=$3
	`

	_, err := r.DB.Exec(
		query,
		c.Quantity,
		c.UpdatedAt,
		c.ID,
	)

	return err
}

// GET CART
func (r *Repository) GetUserCart(userID int64) ([]Cart, error) {

	query := `
	SELECT 
	c.id,
	c.product_id,
	p.name,
	p.price,
	c.quantity,
	c.created_at,
	c.updated_at
	FROM cart c
	JOIN products p ON p.id = c.product_id
	WHERE c.user_id = $1
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	carts := []Cart{}

	for rows.Next() {

		var c Cart

		err := rows.Scan(
			&c.ID,
			&c.ProductID,
			&c.Name,
			&c.Price,
			&c.Quantity,
			&c.CreatedAt,
			&c.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		c.Total = c.Price * c.Quantity

		carts = append(carts, c)
	}
	

	return carts, nil
}

// DELETE
func (r *Repository) DeleteCart(id int64, userID int64) error {

	query := `DELETE FROM cart WHERE id=$1 AND user_id=$2`

	_, err := r.DB.Exec(query, id, userID)

	return err
}
