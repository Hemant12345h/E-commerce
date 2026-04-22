package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=5000 dbname=ecommerce sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to DB:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("DB not reachable:", err)
	}

	log.Println("Connected to PostgreSQL")
	return db
}

func CreateTables(db *sql.DB) {

	// Users table
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		phone TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);`

	_, err := db.Exec(userTable)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	log.Println("Users table is ready")

	// Admin table
	adminTable := `
	CREATE TABLE IF NOT EXISTS admins (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL
	);`

	_, err = db.Exec(adminTable)
	if err != nil {
		log.Fatalf("Failed to create admins table: %v", err)
	}

	log.Println("Admins table is ready")

	// products table

	productTable := `CREATE TABLE IF NOT EXISTS products (
	    id SERIAL PRIMARY KEY,
    name TEXT,
    description TEXT,
    price INT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
	`

	_, err = db.Exec(productTable)
	if err != nil {
		log.Fatalf("Failed to create products table: %v", err)
	}

	log.Println("Products table is ready")

	// Addres table

	// Address table
	addressTable := `
CREATE TABLE IF NOT EXISTS addresses (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    name TEXT,
    phone TEXT,
    city TEXT,
    state TEXT,
    pincode TEXT,
    address1 TEXT,
    address2 TEXT,
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);`

	_, err = db.Exec(addressTable)
	if err != nil {
		log.Fatalf("Failed to create addresses table: %v", err)
	}

	log.Println("Addresses table is ready")

	//cart table

	cartTable := `
CREATE TABLE IF NOT EXISTS cart (
	id SERIAL PRIMARY KEY,
	user_id INT NOT NULL,
	product_id INT NOT NULL,
	quantity INT NOT NULL DEFAULT 1,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

	FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY(product_id) REFERENCES products(id) ON DELETE CASCADE
);
`

_, err = db.Exec(cartTable)
if err != nil {
	log.Fatalf("Failed to create cart table: %v", err)
}

log.Println("Cart table is ready")
}