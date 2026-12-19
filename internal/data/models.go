package data

import (
	"database/sql"
	"errors"
)

// Define a custom ErrRecordNotFound error. We'll return this from our Get() method when
// looking up a movie that doesn't exist in our database.
var (
	ErrRecordNotFound    = errors.New("record not found")
	ErrInsufficientStock = errors.New("insufficient stok")
	ErrEditConflict      = errors.New("edit conflict")
)

// Create a Models struct which wraps the MovieModel. We'll add other models to this,
// like a UserModel and PermissionModel, as our build progresses.
type Models struct {
	DB            *sql.DB
	Produk        ProdukModel
	GrupProduk    GrupProdukModel
	Users         UserModel       // Add a new Users field.
	Tokens        TokenModel      // Add a new Tokens field.
	Permissions   PermissionModel // Add a new Permissions field.
	Pesanan       PesananModel
	Gambar        GambarModel
	Pembayaran    PembayaranModel
	ReservasiStok ReservasiStokModel
}

// For ease of use, we also add a New() method which returns a Models struct containing
// the initialized MovieModel.
func NewModels(db *sql.DB) Models {
	return Models{
		DB:            db,
		Produk:        ProdukModel{DB: db},
		GrupProduk:    GrupProdukModel{DB: db},
		Users:         UserModel{DB: db},       // Initialize a new UserModel instance.
		Tokens:        TokenModel{DB: db},      // Initialize a new TokenModel instance.
		Permissions:   PermissionModel{DB: db}, // Initialize a new PermissionModel instance.
		Pesanan:       PesananModel{DB: db},
		Gambar:        GambarModel{DB: db},
		Pembayaran:    PembayaranModel{DB: db},
		ReservasiStok: ReservasiStokModel{DB: db},
	}
}
