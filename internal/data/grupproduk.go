package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"selforder.pramana.net/internal/validator"
)

type GrupProduk struct {
	ID        int64     `json:"id"`
	Nama      string    `json:"nama"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	Version   int32     `json:"version"`
	Urutan    int32     `json:"urutan"`
}

func ValidateGrupProduk(v *validator.Validator, grupProduk *GrupProduk) {
	v.Check(grupProduk.Nama != "", "nama", "must be provided")
	v.Check(len(grupProduk.Nama) <= 500, "nama", "must not be more than 500 bytes long")

	v.Check(grupProduk.Urutan >= 1, "urutan", "must be greater than or equal to 1")
}

// Define a MovieModel struct type which wraps a sql.DB connection pool.
type GrupProdukModel struct {
	DB *sql.DB
}

// Add a placeholder method for inserting a new record in the movies table.
func (m GrupProdukModel) Insert(grupProduk *GrupProduk) error {
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Mencegah perubahan urutan secara bersamaan.
	_, err = tx.Exec(`
        LOCK TABLE grup_produk IN SHARE ROW EXCLUSIVE MODE
    `)
	if err != nil {
		return err
	}

	// Geser sementara urutan yang terdampak.
	_, err = tx.Exec(`
        UPDATE grup_produk
        SET urutan = -urutan
        WHERE urutan >= $1
    `, grupProduk.Urutan)
	if err != nil {
		return err
	}

	// Kembalikan ke urutan positif dan tambahkan 1.
	_, err = tx.Exec(`
        UPDATE grup_produk
        SET urutan = -urutan + 1
        WHERE urutan < 0
    `)
	if err != nil {
		return err
	}

	// Insert grup baru.
	query := `
        INSERT INTO grup_produk (nama, urutan)
        VALUES ($1, $2)
        RETURNING id, created_at, version
    `

	err = tx.QueryRow(
		query,
		grupProduk.Nama,
		grupProduk.Urutan,
	).Scan(
		&grupProduk.ID,
		&grupProduk.CreatedAt,
		&grupProduk.Version,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (m GrupProdukModel) Update(grupProduk *GrupProduk) error {
	tx, err := m.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		LOCK TABLE grup_produk IN SHARE ROW EXCLUSIVE MODE
	`)
	if err != nil {
		return err
	}

	var oldUrutan int32

	err = tx.QueryRow(`
		SELECT urutan
		FROM grup_produk
		WHERE id = $1
	`, grupProduk.ID).Scan(&oldUrutan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRecordNotFound
		}
		return err
	}

	if grupProduk.Urutan != oldUrutan {
		if grupProduk.Urutan < oldUrutan {
			// Pindah ke atas.
			_, err = tx.Exec(`
            UPDATE grup_produk
            SET urutan = -urutan
            WHERE urutan >= $1 AND urutan < $2
        `, grupProduk.Urutan, oldUrutan)

			if err != nil {
				return err
			}

			// Geser grup lain satu posisi ke bawah.
			_, err = tx.Exec(`
            UPDATE grup_produk
            SET urutan = -urutan + 1
            WHERE urutan < 0
        `)
		} else {
			// Pindah ke bawah.
			_, err = tx.Exec(`
            UPDATE grup_produk
            SET urutan = -urutan
            WHERE urutan > $1 AND urutan <= $2
        `, oldUrutan, grupProduk.Urutan)

			if err != nil {
				return err
			}

			// Geser grup lain satu posisi ke atas.
			_, err = tx.Exec(`
            UPDATE grup_produk
            SET urutan = -urutan - 1
            WHERE urutan < 0
        `)
		}

		if err != nil {
			return err
		}
	}

	query := `
		UPDATE grup_produk
		SET nama = $1,
		    urutan = $2,
		    version = version + 1
		WHERE id = $3
		RETURNING version
	`

	err = tx.QueryRow(
		query,
		grupProduk.Nama,
		grupProduk.Urutan,
		grupProduk.ID,
	).Scan(&grupProduk.Version)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRecordNotFound
		}
		return err
	}

	return tx.Commit()
}

func (m GrupProdukModel) GetById(id int64) (*GrupProduk, error) {
	if id == 0 {
		return nil, ErrRecordNotFound
	}

	query := `
	SELECT id, nama, urutan, version
	FROM grup_produk
	WHERE id = $1`

	var grup GrupProduk

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&grup.ID,
		&grup.Nama,
		&grup.Urutan,
		&grup.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}
	// Otherwise, return a pointer to the Movie struct.
	return &grup, nil

}
