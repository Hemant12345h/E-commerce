package admin

import "database/sql"

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

// Get admin by email
func (r *Repository) GetAdminByEmail(email string) (*Admin, error) {
	query := `SELECT id, email, password FROM admins WHERE email=$1`

	row := r.DB.QueryRow(query, email)

	var admin Admin
	err := row.Scan(&admin.ID, &admin.Email, &admin.Password)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &admin, nil
}

// Create admin
func (r *Repository) CreateAdmin(admin *Admin) error {
	query := `INSERT INTO admins (email, password) VALUES ($1, $2)`
	_, err := r.DB.Exec(query, admin.Email, admin.Password)
	return err
}