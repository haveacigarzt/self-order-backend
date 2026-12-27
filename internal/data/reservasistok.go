package data

import (
	"context"
	"database/sql"
	"time"
)

type ReservasiStok struct {
	ID        int64     `json:"id"`
	PesananID int64     `json:"pesanan_id"`
	ProdukID  int64     `json:"produk_id"`
	Quantity  int       `json:"quantity"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type ReservasiStokModel struct {
	DB *sql.DB
}

func (m ReservasiStokModel) GetReservasiStokActive(pesananID int64) ([]*ReservasiStok, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
        SELECT
            id,
            pesanan_id,
            produk_id,
            quantity,
            status,
            expires_at,
            created_at
        FROM reservasi_stok
        WHERE pesanan_id = $1
          AND status = 'active'
          AND expires_at > NOW()
        ORDER BY id ASC
    `

	rows, err := m.DB.QueryContext(ctx, query, pesananID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservasi := []*ReservasiStok{}

	for rows.Next() {
		var r ReservasiStok

		err := rows.Scan(
			&r.ID,
			&r.PesananID,
			&r.ProdukID,
			&r.Quantity,
			&r.Status,
			&r.ExpiresAt,
			&r.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		reservasi = append(reservasi, &r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reservasi, nil
}

func (m ReservasiStokModel) GetActiveTx(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
) ([]*ReservasiStok, error) {
	query := `
        SELECT
            id,
            pesanan_id,
            produk_id,
            quantity,
            status,
            expires_at,
            created_at
        FROM reservasi_stok
        WHERE pesanan_id = $1
          AND status = 'active'
          AND expires_at > NOW()
        ORDER BY id ASC
    `

	rows, err := tx.QueryContext(ctx, query, pesananID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservasi := []*ReservasiStok{}

	for rows.Next() {
		var r ReservasiStok

		err := rows.Scan(
			&r.ID,
			&r.PesananID,
			&r.ProdukID,
			&r.Quantity,
			&r.Status,
			&r.ExpiresAt,
			&r.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		reservasi = append(reservasi, &r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reservasi, nil
}

func (m ReservasiStokModel) UpdateStatusTx(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
	status string,
) error {
	query := `
		UPDATE reservasi_stok
		SET status = $1,
		    updated_at = NOW()
		WHERE pesanan_id = $2
		  AND status = 'active'
	`

	result, err := tx.ExecContext(ctx, query, status, pesananID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

func (m ReservasiStokModel) GetByPesananIDForUpdateTX(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
) (*[]ReservasiStok, error) {
	// 1. Ambil seluruh reservasi stok berdasarkan pesanan_id.
	query := `
		SELECT produk_id, quantity
		FROM reservasi_stok
		WHERE pesanan_id = $1
		FOR UPDATE
	`

	rows, err := tx.QueryContext(ctx, query, pesananID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservasiStok []ReservasiStok

	for rows.Next() {
		var r ReservasiStok

		err := rows.Scan(&r.ProdukID, &r.Quantity)
		if err != nil {
			return nil, err
		}

		reservasiStok = append(reservasiStok, r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &reservasiStok, nil
}
