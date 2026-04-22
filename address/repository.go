package address

import "database/sql"

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) AddAddress(addr Address) error {

	query := `INSERT INTO addresses 
	(user_id, name, phone, city, state, pincode, address1, address2, is_default, created_at, updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`

	_, err := r.DB.Exec(query,
		addr.UserID,
		addr.Name,
		addr.Phone,
		addr.City,
		addr.State,
		addr.Pincode,
		addr.Address1,
		addr.Address2,
		addr.IsDefault,
		addr.CreatedAt,
		addr.UpdatedAt,
	)

	return err
}

// get all address
func (r *Repository) GetUserAddresses(userID int64) ([]Address, error) {

	query := `SELECT 
	id, user_id, name, phone, city, state, pincode,
	address1, address2, is_default, created_at, updated_at
	FROM addresses
	WHERE user_id = $1
	ORDER BY id DESC`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []Address

	for rows.Next() {
		var addr Address

		err := rows.Scan(
			&addr.ID,
			&addr.UserID,
			&addr.Name,
			&addr.Phone,
			&addr.City,
			&addr.State,
			&addr.Pincode,
			&addr.Address1,
			&addr.Address2,
			&addr.IsDefault,
			&addr.CreatedAt,
			&addr.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		addresses = append(addresses, addr)
	}

	return addresses, nil
}
// get single address by id

func (r *Repository) GetAddressByID(id int64, userID int64) (*Address, error) {

	query := `SELECT 
	id, user_id, name, phone, city, state, pincode,
	address1, address2, is_default, created_at, updated_at
	FROM addresses
	WHERE id=$1 AND user_id=$2`

	row := r.DB.QueryRow(query, id, userID)

	var addr Address

	err := row.Scan(
		&addr.ID,
		&addr.UserID,
		&addr.Name,
		&addr.Phone,
		&addr.City,
		&addr.State,
		&addr.Pincode,
		&addr.Address1,
		&addr.Address2,
		&addr.IsDefault,
		&addr.CreatedAt,
		&addr.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &addr, nil
}

// update address

func (r *Repository) UpdateAddress(addr Address) error {

	query := `
	UPDATE addresses SET
	name=$1,
	phone=$2,
	city=$3,
	state=$4,
	pincode=$5,
	address1=$6,
	address2=$7,
	is_default=$8,
	updated_at=$9
	WHERE id=$10 AND user_id=$11
	`

	_, err := r.DB.Exec(
		query,
		addr.Name,
		addr.Phone,
		addr.City,
		addr.State,
		addr.Pincode,
		addr.Address1,
		addr.Address2,
		addr.IsDefault,
		addr.UpdatedAt,
		addr.ID,
		addr.UserID,
	)

	return err
}
// delete address form database
func (r *Repository) DeleteAddress(id int64, userID int64) error {

	query := `DELETE FROM addresses WHERE id=$1 AND user_id=$2`

	_, err := r.DB.Exec(query, id, userID)

	return err
}