package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/validator"
)

type PesananStatus string

const (
	PesananPendingPayment PesananStatus = "pending_payment"
	PesananPaid           PesananStatus = "paid"
	PesananCooking        PesananStatus = "cooking"
	PesananServed         PesananStatus = "served"
	PesananConfirmed      PesananStatus = "confirmed"
)

type Pesanan struct {
	ID          int64         `json:"id"`
	NoMeja      string        `json:"no_meja"`
	Status      PesananStatus `json:"status"`
	IDTransaksi *string       `json:"id_transaksi"`
	TotalAmount float64       `json:"total_amount"`
	NamaPemesan *string       `json:"nama_pemesan"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Catatan     *string       `json:"catatan"`
}

type PesananProduk struct {
	ID             int64           `json:"id"`
	PesananID      int64           `json:"pesanan_id"`
	Produk         Produk          `json:"produk"`
	HargaSaatPesan decimal.Decimal `json:"harga_saat_pesan"`
	Subtotal       decimal.Decimal `json:"subtotal"`
	ProdukTerkait  []Produk        `json:"produk_terkait"`
}

type PesananProdukInput struct {
	ProdukID *int64  `json:"produk_id"`
	Catatan  *string `json:"catatan"`
	Quantity *int64  `json:"quantity"`
}

func ValidatePesananProduk(v *validator.Validator, input *PesananProdukInput) {
	v.Check(input.ProdukID != nil, "produk_id", "harus diisi")
	v.Check(input.ProdukID == nil || *input.ProdukID > 0, "produk_id", "harus lebih besar dari 0")

	v.Check(input.Quantity != nil, "quantity", "harus diisi")
	v.Check(input.Quantity == nil || *input.Quantity > 0, "quantity", "harus lebih besar dari 0")

	if input.Catatan != nil {
		v.Check(len(*input.Catatan) <= 1000, "catatan", "maksimal 1000 karakter")
	}
}

type PesananPembayaranInput struct {
	NamaPemesan      string  `json:"nama_pemesan"`
	EmailPemesan     *string `json:"email_pemesan"`
	MetodePembayaran string  `json:"metode_pembayaran"`
}

func ValidatePesananPembayaran(v *validator.Validator, input *PesananPembayaranInput) {
	v.Check(input.NamaPemesan != "", "nama_pemesan", "Nama pemesan wajib diisi")
	v.Check(len(input.NamaPemesan) <= 100, "nama_pemesan", "Nama pemesan maksimal 100 karakter")

	if input.EmailPemesan != nil && *input.EmailPemesan != "" {
		v.Check(
			validator.Matches(*input.EmailPemesan, validator.EmailRX),
			"email_pemesan",
			"Format email tidak valid",
		)
	}

	v.Check(input.MetodePembayaran != "", "metode_pembayaran", "Metode pembayaran wajib dipilih")
	v.Check(
		slices.Contains([]string{"qris", "cash", "transfer"}, input.MetodePembayaran),
		"metode_pembayaran",
		"Metode pembayaran tidak valid",
	)
}

type PembayaranResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type PesananModel struct {
	DB *sql.DB
}

func (m PesananModel) GetPesananProdukByIDTransaksi(token string) (*[]PesananProduk, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id
		FROM pesanan
		WHERE id_transaksi = $1
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token).Scan(
		&pesanan.ID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return &[]PesananProduk{}, nil
	}

	if err != nil {
		return nil, err
	}

	query = `
    SELECT
        pp.id,
        pp.pesanan_id,
        pp.produk_id,
        pp.qty,
        pp.catatan,
        pp.harga_saat_pesan,
        pp.subtotal,
        p.nama,
        p.slug,
        p.deskripsi,
        p.stok,
        p.harga,
        p.version,
        p.grup_id,
        COALESCE(
				(
						SELECT jsonb_agg(
								jsonb_build_object(
										'id', pr.id,
										'nama', pr.nama,
										'slug', pr.slug,
										'deskripsi', pr.deskripsi,
										'stok', pr.stok,
										'harga', pr.harga,
										'version', pr.version,
										'grup_id', pr.grup_id
								)
								ORDER BY pr.id
						)
						FROM produk_terkait pt
						JOIN produk pr ON pr.id = pt.produk_id_b
						WHERE pt.produk_id_a = pp.produk_id

						-- Tidak menampilkan produk yang sudah ada di keranjang
						AND NOT EXISTS (
								SELECT 1
								FROM pesanan_produk pp2
								WHERE pp2.pesanan_id = pp.pesanan_id
									AND pp2.produk_id = pr.id
						)

						-- Tidak menampilkan rekomendasi yang sudah muncul sebelumnya
						AND NOT EXISTS (
								SELECT 1
								FROM pesanan_produk pp3
								JOIN produk_terkait pt3
										ON pt3.produk_id_a = pp3.produk_id
								WHERE pp3.pesanan_id = pp.pesanan_id
									AND pt3.produk_id_b = pr.id
									AND pp3.id < pp.id
						)
				),
				'[]'::jsonb
		) AS produk_terkait
    FROM pesanan_produk pp
    JOIN produk p ON p.id = pp.produk_id
    WHERE pp.pesanan_id = $1
	`

	rows, err := m.DB.QueryContext(ctx, query, pesanan.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pesananProduk := make([]PesananProduk, 0)

	for rows.Next() {
		var produk PesananProduk
		var produkTerkaitJSON []byte

		err := rows.Scan(
			&produk.ID,
			&produk.PesananID,
			&produk.Produk.ID,
			&produk.Produk.Qty,
			&produk.Produk.Catatan,
			&produk.HargaSaatPesan,
			&produk.Subtotal,
			&produk.Produk.Nama,
			&produk.Produk.Slug,
			&produk.Produk.Deskripsi,
			&produk.Produk.Stok,
			&produk.Produk.Harga,
			&produk.Produk.Version,
			&produk.Produk.GrupID,
			&produkTerkaitJSON,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(produkTerkaitJSON, &produk.ProdukTerkait); err != nil {
			return nil, err
		}

		pesananProduk = append(pesananProduk, produk)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return &pesananProduk, nil
}

func (m PesananModel) GetPesananByIDTransaksi(token string) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id, total_amount
		FROM pesanan
		WHERE id_transaksi = $1
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token).Scan(
		&pesanan.ID,
		&pesanan.TotalAmount,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &pesanan, nil
}

// Add a placeholder method for deleting a specific record from the movies table.
func (m PesananModel) DeletePesananProduk(produkId int64, pesananId int64) error {
	if produkId < 1 {
		return ErrRecordNotFound
	}

	if pesananId < 1 {
		return ErrRecordNotFound
	}

	query := `
	DELETE FROM pesanan_produk
	WHERE produk_id = $1 AND pesanan_id = $2`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, produkId, pesananId)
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
