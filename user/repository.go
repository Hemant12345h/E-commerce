package user

import "database/sql"

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateUser(user *User) error {
	query := `
	INSERT INTO users (name, email, phone, password)
	VALUES ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(query, user.Name, user.Email, user.Phone, user.Password)
	return err
}
func (r *Repository) GetUserByEmail(email string) (*User, error) {
	query := `SELECT id, name, email, phone, password FROM users WHERE email=$1`

	row := r.DB.QueryRow(query, email)

	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Phone, &user.Password)

	if err == sql.ErrNoRows {
		return nil, nil // 👈 IMPORTANT (user not found)
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}