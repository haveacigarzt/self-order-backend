package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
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
	ID                   int64            `json:"id"`
	NoMeja               string           `json:"no_meja"`
	Status               PesananStatus    `json:"status"`
	IDTransaksi          *string          `json:"id_transaksi"`
	TotalAmount          float64          `json:"total_amount"`
	TotalAmountFormatted string           `json:"total_amount_formatted"`
	CreatedAtFormatted   string           `json:"created_at_formatted"`
	NamaPemesan          *string          `json:"nama_pemesan"`
	EmailPemesan         *string          `json:"email_pemesan"`
	CreatedAt            time.Time        `json:"created_at"`
	UpdatedAt            time.Time        `json:"updated_at"`
	Catatan              *string          `json:"catatan"`
	StatusTimeline       []StatusTimeline `json:"status_timeline"`
	PesananProduk        []PesananProduk  `json:"pesanan_produk"`
	QtyItems             uint16           `json:"qty_items"`
	Antrean              sql.NullInt64    `json:"antrean"`
	EstimasiWaktuTunggu  sql.NullInt64    `json:"estimasi_waktu_tunggu"`
}

type StatusTimeline struct {
	// PesananID int64
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	CreatedAtFormatted string    `json:"created_at_formatted"`
}

type CountPesanan struct {
	Paid    int32
	Cooking int32
	Served  int32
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
	Quantity *int    `json:"quantity"`
}

type PesananProdukReduce struct {
	ReduceBy *int `json:"reduce_by"`
}

type CartItem struct {
	ProdukID int64
	Quantity uint16
}

type StockConflict struct {
	ProdukID  int64  `json:"produk_id"`
	Nama      string `json:"nama"`
	Requested int    `json:"requested"`
	Available int    `json:"available"`
	ReduceBy  int    `json:"reduce_by"`
}

type StockConflictError struct {
	Conflicts []StockConflict
}

func (e *StockConflictError) Error() string {
	return ErrInsufficientStock.Error()
}

func (e *StockConflictError) Unwrap() error {
	return ErrInsufficientStock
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

func ValidatePesananProdukReduce(v *validator.Validator, input *PesananProdukReduce) {
	v.Check(input.ReduceBy != nil, "reduce_by", "harus diisi")
	v.Check(input.ReduceBy == nil || *input.ReduceBy > 0, "reduce_by", "harus lebih besar dari 0")
}

func ToCartItems(items []PesananProduk) []CartItem {
	cartItems := make([]CartItem, 0, len(items))

	for _, item := range items {
		cartItems = append(cartItems, CartItem{
			ProdukID: item.Produk.ID,
			Quantity: item.Produk.Qty,
		})
	}

	return cartItems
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
}

type PembayaranResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
	PesananID   int64  `json:"pesanan_id"`
}

type PembayaranErrorResponse struct {
	Error string `json:"error"`
}

type PesananModel struct {
	DB *sql.DB
}

func (m PesananModel) GetPesananProdukByIDTransaksi(token string, nomorMeja int) (*[]PesananProduk, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id
		FROM pesanan
		WHERE id_transaksi = $1
		AND no_meja = $2
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token, nomorMeja).Scan(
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

func (m PesananModel) GetPesananProdukByIDTransaksiPending(token string, nomorMeja int) (int64, *[]PesananProduk, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id
		FROM pesanan
		WHERE id_transaksi LIKE $1 || '-%'
		AND status = 'pending_payment'
		AND no_meja = $2
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token, nomorMeja).Scan(
		&pesanan.ID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, &[]PesananProduk{}, nil
	}

	if err != nil {
		return 0, nil, err
	}

	// fmt.Println(pesanan.ID)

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
              AND NOT EXISTS (
                  SELECT 1
                  FROM pesanan_produk pp2
                  WHERE pp2.pesanan_id = pp.pesanan_id
                    AND pp2.produk_id = pr.id
              )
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
		return 0, nil, err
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
			return 0, nil, err
		}

		if err := json.Unmarshal(produkTerkaitJSON, &produk.ProdukTerkait); err != nil {
			return 0, nil, err
		}

		pesananProduk = append(pesananProduk, produk)
	}

	if err = rows.Err(); err != nil {
		return 0, nil, err
	}

	return pesanan.ID, &pesananProduk, nil
}

func (m PesananModel) GetPesananProdukByPesananID(pesananID int64) (*[]PesananProduk, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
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
              AND NOT EXISTS (
                  SELECT 1
                  FROM pesanan_produk pp2
                  WHERE pp2.pesanan_id = pp.pesanan_id
                    AND pp2.produk_id = pr.id
              )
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

	rows, err := m.DB.QueryContext(ctx, query, pesananID)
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
		SELECT id, total_amount, status
		FROM pesanan
		WHERE id_transaksi = $1
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token).Scan(
		&pesanan.ID,
		&pesanan.TotalAmount,
		&pesanan.Status,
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

func (m PesananModel) GetPesananByID(id int64, token string) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
    WITH waktu_status AS (
    SELECT
        pesanan_id,
        MIN(created_at) FILTER (
            WHERE status = 'paid'
        ) AS paid_at,
        MIN(created_at) FILTER (
            WHERE status = 'cooking'
        ) AS cooking_at,
        MIN(created_at) FILTER (
            WHERE status = 'served'
        ) AS served_at
    FROM status_timeline
    GROUP BY pesanan_id
),
data_antrean AS (
    SELECT
        p.id,
        p.status,
        p.created_at,
        ws.paid_at,
        ws.cooking_at,
        ws.served_at
    FROM pesanan p
    LEFT JOIN waktu_status ws
        ON ws.pesanan_id = p.id
    WHERE p.status IN (
        'paid',
        'cooking',
        'served'
    )
),
jumlah AS (
    SELECT
        COUNT(*) FILTER (
            WHERE status = 'served'
        ) AS total_served,

        COUNT(*) FILTER (
            WHERE status = 'cooking'
        ) AS total_cooking
    FROM data_antrean
),
urutan AS (
    SELECT
        da.*,
        ROW_NUMBER() OVER (
            PARTITION BY status
            ORDER BY
                CASE
                    WHEN status = 'served'
                        THEN served_at
                    WHEN status = 'cooking'
                        THEN cooking_at
                    WHEN status = 'paid'
                        THEN COALESCE(paid_at, created_at)
                END ASC NULLS LAST,
                id ASC
        ) AS nomor_urutan
    FROM data_antrean da
),
antrean AS (
    SELECT
        u.id,
        u.status,
        CASE
            WHEN u.status = 'served'
                THEN u.nomor_urutan

            WHEN u.status = 'cooking'
                THEN j.total_served + u.nomor_urutan

            WHEN u.status = 'paid'
                THEN j.total_served
                   + j.total_cooking
                   + u.nomor_urutan
        END AS nomor_antrean
    FROM urutan u
    CROSS JOIN jumlah j
),
estimasi_pesanan AS (
    SELECT
        pp.pesanan_id,
        MAX(pr.estimasi_waktu_pembuatan) AS estimasi_menit
    FROM pesanan_produk pp
    JOIN produk pr
        ON pr.id = pp.produk_id
    GROUP BY pp.pesanan_id
),
estimasi_antrean AS (
    SELECT
        a.id,
        CASE
            WHEN a.status = 'served' THEN 0
            ELSE COALESCE(
                SUM(
                    CASE
                        WHEN a_sebelumnya.status = 'served'
                            THEN 0
                        ELSE COALESCE(
                            ep_sebelumnya.estimasi_menit,
                            0
                        )
                    END
                ),
                0
            )
            +
            CASE
                WHEN a.status = 'paid'
                    THEN COALESCE(ep.estimasi_menit, 0)
                ELSE 0
            END
        END AS estimasi_waktu_tunggu
    FROM antrean a
    LEFT JOIN estimasi_pesanan ep
        ON ep.pesanan_id = a.id
    LEFT JOIN antrean a_sebelumnya
        ON a_sebelumnya.nomor_antrean < a.nomor_antrean
    LEFT JOIN estimasi_pesanan ep_sebelumnya
        ON ep_sebelumnya.pesanan_id = a_sebelumnya.id
    GROUP BY
        a.id,
        a.status,
        ep.estimasi_menit
)
SELECT
    p.id,
    p.no_meja,
    p.status,
    p.id_transaksi,
    p.total_amount,
    p.nama_pemesan,
    p.email_pemesan,
    p.catatan,
    p.created_at,
    p.updated_at,
    st.status AS status_timeline,
    st.created_at AS status_created_at,
    a.nomor_antrean,
    ea.estimasi_waktu_tunggu
FROM pesanan p
LEFT JOIN status_timeline st
    ON st.pesanan_id = p.id
LEFT JOIN antrean a
    ON a.id = p.id
LEFT JOIN estimasi_antrean ea
    ON ea.id = p.id
WHERE p.id = $1
    AND p.id_transaksi LIKE $2 || '-%'
    AND p.status != 'pending_payment'
ORDER BY st.created_at ASC
`

	rows, err := m.DB.QueryContext(ctx, query, id, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pesanan Pesanan
	found := false

	for rows.Next() {
		var timelineStatus sql.NullString
		var timelineCreatedAt sql.NullTime

		err := rows.Scan(
			&pesanan.ID,
			&pesanan.NoMeja,
			&pesanan.Status,
			&pesanan.IDTransaksi,
			&pesanan.TotalAmount,
			&pesanan.NamaPemesan,
			&pesanan.EmailPemesan,
			&pesanan.Catatan,
			&pesanan.CreatedAt,
			&pesanan.UpdatedAt,
			&timelineStatus,
			&timelineCreatedAt,
			&pesanan.Antrean,
			&pesanan.EstimasiWaktuTunggu,
		)
		if err != nil {
			return nil, err
		}

		found = true

		if timelineStatus.Valid && timelineCreatedAt.Valid {
			pesanan.StatusTimeline = append(
				pesanan.StatusTimeline,
				StatusTimeline{
					Status:    timelineStatus.String,
					CreatedAt: timelineCreatedAt.Time,
				},
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrRecordNotFound
	}

	return &pesanan, nil
}

func (m PesananModel) GetPesananByIDOnly(id int64) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
        SELECT
            p.id,
            p.no_meja,
            p.status,
            p.id_transaksi,
            p.total_amount,
            p.nama_pemesan,
            p.email_pemesan,
            p.catatan,
            p.created_at,
            p.updated_at,
            st.status,
            st.created_at
        FROM pesanan p
        LEFT JOIN status_timeline st
            ON st.pesanan_id = p.id
        WHERE p.id = $1
        ORDER BY st.created_at ASC
    `

	rows, err := m.DB.QueryContext(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var p Pesanan
	found := false

	for rows.Next() {
		var timelineStatus sql.NullString
		var timelineCreatedAt sql.NullTime

		err := rows.Scan(
			&p.ID,
			&p.NoMeja,
			&p.Status,
			&p.IDTransaksi,
			&p.TotalAmount,
			&p.NamaPemesan,
			&p.EmailPemesan,
			&p.Catatan,
			&p.CreatedAt,
			&p.UpdatedAt,
			&timelineStatus,
			&timelineCreatedAt,
		)
		if err != nil {
			return nil, err
		}

		found = true

		if timelineStatus.Valid && timelineCreatedAt.Valid {
			p.StatusTimeline = append(
				p.StatusTimeline,
				StatusTimeline{
					Status:    timelineStatus.String,
					CreatedAt: timelineCreatedAt.Time,
				},
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrRecordNotFound
	}

	produk, err := m.GetPesananProduk(p.ID)
	if err != nil {
		return nil, err
	}

	p.PesananProduk = produk

	return &p, nil
}

func (m PesananModel) GetPesananByIDAndStatus(id int64, status string) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id, total_amount, status, nama_pemesan
		FROM pesanan
		WHERE id = $1
		AND status = $2
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, id, status).Scan(
		&pesanan.ID,
		&pesanan.TotalAmount,
		&pesanan.Status,
		&pesanan.NamaPemesan,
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

func (m PesananModel) ListPesananByIDTransaksi(token string, statusExclude string) (*[]Pesanan, error) {
	query := `
        SELECT id, no_meja, status, total_amount, nama_pemesan, created_at, catatan
        FROM pesanan
        WHERE id_transaksi LIKE $1 || '-%'
				AND status != $2
        ORDER BY created_at DESC
    `

	rows, err := m.DB.Query(query, token, statusExclude)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pesanan := []Pesanan{}

	for rows.Next() {
		var p Pesanan

		// Sesuaikan dengan seluruh kolom tabel pesanan.
		err := rows.Scan(
			&p.ID, &p.NoMeja, &p.Status, &p.TotalAmount, &p.NamaPemesan, &p.CreatedAt, &p.Catatan,
		)
		if err != nil {
			return nil, err
		}

		pesanan = append(pesanan, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &pesanan, nil
}

func (m PesananModel) ListPesanan(status string) ([]Pesanan, error) {
	query := `
        SELECT
            p.id,
            p.no_meja,
            p.status,
            p.id_transaksi,
            p.total_amount,
            p.nama_pemesan,
            p.email_pemesan,
            p.catatan,
            p.created_at,
            p.updated_at,
            st.status,
            st.created_at
        FROM pesanan p
        LEFT JOIN status_timeline st
            ON st.pesanan_id = p.id
        WHERE p.status = $1
        ORDER BY p.updated_at ASC, st.created_at ASC
    `

	rows, err := m.DB.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pesananList := []Pesanan{}
	pesananMap := make(map[int64]int)

	for rows.Next() {
		var p Pesanan
		var timelineStatus sql.NullString
		var timelineCreatedAt sql.NullTime

		err := rows.Scan(
			&p.ID,
			&p.NoMeja,
			&p.Status,
			&p.IDTransaksi,
			&p.TotalAmount,
			&p.NamaPemesan,
			&p.EmailPemesan,
			&p.Catatan,
			&p.CreatedAt,
			&p.UpdatedAt,
			&timelineStatus,
			&timelineCreatedAt,
		)
		if err != nil {
			return nil, err
		}

		index, exists := pesananMap[p.ID]

		if !exists {
			p.StatusTimeline = []StatusTimeline{}
			p.PesananProduk = []PesananProduk{}

			pesananList = append(pesananList, p)
			index = len(pesananList) - 1
			pesananMap[p.ID] = index
		}

		if timelineStatus.Valid {
			pesananList[index].StatusTimeline = append(
				pesananList[index].StatusTimeline,
				StatusTimeline{
					Status:    timelineStatus.String,
					CreatedAt: timelineCreatedAt.Time,
				},
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Ambil detail produk setiap pesanan.
	for i := range pesananList {
		produk, err := m.GetPesananProduk(pesananList[i].ID)
		if err != nil {
			return nil, err
		}

		pesananList[i].PesananProduk = produk
	}

	return pesananList, nil
}

func (m PesananModel) CountPesanan() (CountPesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT
			COUNT(*) FILTER (WHERE status = 'paid'),
			COUNT(*) FILTER (WHERE status = 'cooking'),
			COUNT(*) FILTER (WHERE status = 'served')
		FROM pesanan
	`

	var result CountPesanan

	err := m.DB.QueryRowContext(ctx, query).Scan(
		&result.Paid,
		&result.Cooking,
		&result.Served,
	)
	if err != nil {
		return CountPesanan{}, err
	}

	return result, nil
}

func (m PesananModel) GetPesananProduk(pesananID int64) ([]PesananProduk, error) {
	query := `
        SELECT
						pp.id,
            pp.pesanan_id,
            pp.produk_id,
            pp.qty,
            pp.catatan,
            pp.harga_saat_pesan,
            pp.subtotal,
            p.nama
        FROM pesanan_produk pp
        INNER JOIN produk p
            ON p.id = pp.produk_id
        WHERE pp.pesanan_id = $1
        ORDER BY pp.produk_id ASC
    `

	rows, err := m.DB.Query(query, pesananID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	produkList := []PesananProduk{}

	for rows.Next() {
		var pp PesananProduk

		err := rows.Scan(
			&pp.ID,
			&pp.PesananID,
			&pp.Produk.ID,
			&pp.Produk.Qty,
			&pp.Produk.Catatan,
			&pp.HargaSaatPesan,
			&pp.Subtotal,
			&pp.Produk.Nama,
		)
		if err != nil {
			return nil, err
		}

		produkList = append(produkList, pp)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return produkList, nil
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

func (m PesananModel) ReducePesananProduk(
	produkId int64,
	pesananId int64,
	reduceBy int,
) (int, decimal.Decimal, error) {

	if produkId < 1 || pesananId < 1 || reduceBy < 1 {
		return 0, decimal.Zero, ErrRecordNotFound
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, decimal.Zero, err
	}
	defer tx.Rollback()

	// 1. Lock pesanan agar tidak dimodifikasi bersamaan.
	var orderID int64

	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM pesanan
		WHERE id = $1
		FOR UPDATE
	`, pesananId).Scan(&orderID)

	if err != nil {
		return 0, decimal.Zero, err
	}

	// 2. Kurangi qty atau hapus produk jika qty habis.
	query := `
		DELETE FROM pesanan_produk
		WHERE produk_id = $2
			AND pesanan_id = $3
			AND qty = $1
	`

	result, err := tx.ExecContext(ctx, query, reduceBy, produkId, pesananId)
	if err != nil {
		return 0, decimal.Zero, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, decimal.Zero, err
	}

	qtyAfter := 0

	if rowsAffected == 0 {
		query = `
			UPDATE pesanan_produk
			SET qty = qty - $1
			WHERE produk_id = $2
					AND pesanan_id = $3
					AND qty > $1
			RETURNING qty
		`

		err = tx.QueryRowContext(
			ctx,
			query,
			reduceBy,
			produkId,
			pesananId,
		).Scan(&qtyAfter)

		if err != nil {
			return 0, decimal.Zero, err
		}
	}

	// 3. Hitung ulang total pesanan.
	var totalAmount decimal.Decimal

	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(subtotal), 0)
		FROM pesanan_produk
		WHERE pesanan_id = $1
	`, pesananId).Scan(&totalAmount)

	if err != nil {
		return 0, decimal.Zero, err
	}

	// 4. Update total_amount.
	_, err = tx.ExecContext(ctx, `
		UPDATE pesanan
		SET total_amount = $1,
			updated_at = NOW()
		WHERE id = $2
	`, totalAmount, pesananId)

	if err != nil {
		return 0, decimal.Zero, err
	}

	// 5. Commit.
	err = tx.Commit()
	if err != nil {
		return 0, decimal.Zero, err
	}

	return qtyAfter, totalAmount, nil
}

func (m PesananModel) Update(ctx context.Context, tx *sql.Tx, pesananId int64, status string) error {
	query := `
        UPDATE pesanan
        SET status = $1, updated_at = NOW()
        WHERE id = $2
    `

	result, err := tx.ExecContext(ctx, query, status, pesananId)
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

func (m PesananModel) GetByIDForUpdateTX(
	ctx context.Context,
	tx *sql.Tx,
	id int64,
) (*Pesanan, error) {
	query := `
		SELECT id, status
		FROM pesanan
		WHERE id = $1
		FOR UPDATE
	`

	var pesanan Pesanan

	err := tx.QueryRowContext(ctx, query, id).Scan(
		&pesanan.ID,
		&pesanan.Status,
	)

	if err != nil {
		return nil, err
	}

	return &pesanan, nil
}

func (m PesananModel) UpdateStatus(pesananId int64, status string) error {
	query := `
        UPDATE pesanan
        SET status = $1, updated_at = NOW()
        WHERE id = $2
    `

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, status, pesananId)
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

func (m PesananModel) UpdateStatusTx(ctx context.Context, tx *sql.Tx, pesananId int64, status string) error {
	query := `
        UPDATE pesanan
        SET status = $1, updated_at = NOW()
        WHERE id = $2
    `

	result, err := tx.ExecContext(ctx, query, status, pesananId)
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

func (m PesananModel) UpdateKetTx(ctx context.Context, tx *sql.Tx, pesananId int64, nama string, email string) error {
	query := `
        UPDATE pesanan
        SET nama_pemesan = $1, email_pemesan = $2, updated_at = NOW()
        WHERE id = $3
    `

	result, err := tx.ExecContext(ctx, query, nama, email, pesananId)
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

func (m PesananModel) GetPesananByIDTransaksiPending(token string) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id, total_amount, status
		FROM pesanan
		WHERE id_transaksi LIKE $1 || '-%'
		AND status = 'pending_payment'
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, token).Scan(
		&pesanan.ID,
		&pesanan.TotalAmount,
		&pesanan.Status,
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

func (m PesananModel) GetPesananByIDAndTransaksiIDPending(id int64, token string) (*Pesanan, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT id, total_amount, status
		FROM pesanan
		WHERE id = $1
		AND id_transaksi LIKE $2 || '-%'
		AND status = 'pending_payment'
	`

	var pesanan Pesanan

	err := m.DB.QueryRowContext(ctx, query, id, token).Scan(
		&pesanan.ID,
		&pesanan.TotalAmount,
		&pesanan.Status,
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

func (m PesananModel) InsertTx(
	ctx context.Context,
	tx *sql.Tx,
	nomorMeja int,
	idTransaksi string,
) (int64, error) {
	var pesananID int64

	query := `
        INSERT INTO pesanan (no_meja, id_transaksi)
        VALUES ($1, $2)
        RETURNING id
    `

	err := tx.QueryRowContext(
		ctx,
		query,
		nomorMeja,
		idTransaksi,
	).Scan(&pesananID)

	if err != nil {
		return 0, err
	}

	return pesananID, nil
}

func (m PesananModel) GetByIDTransaksiForUpdateTx(
	ctx context.Context,
	tx *sql.Tx,
	idTransaksi string,
) (int64, string, error) {
	var pesananID int64
	var status string

	query := `
        SELECT pesanan_id, status
        FROM pesanan
        WHERE id_transaksi = $1
        FOR UPDATE
    `

	err := tx.QueryRowContext(
		ctx,
		query,
		idTransaksi,
	).Scan(&pesananID, &status)

	if err != nil {
		return 0, "", err
	}

	return pesananID, status, nil
}

func (m PesananModel) InsertStatusTimelineTX(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
	status string,
	actor string,
) error {
	query := `
        INSERT INTO status_timeline (pesanan_id, status, actor_type)
        VALUES ($1, $2, $3)
    `

	_, err := tx.ExecContext(
		ctx,
		query,
		pesananID,
		status,
		actor,
	)

	return err
}

func (m PesananModel) InsertOrUpdatePesananProdukTx(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
	produkID int64,
	quantity int,
	catatan string,
) (int64, error) {
	var detailID int64

	query := `
        INSERT INTO pesanan_produk (
            pesanan_id,
            produk_id,
            qty,
            catatan,
            harga_saat_pesan
        )
        SELECT
            $1,
            p.id,
            $3,
            $4,
            p.harga
        FROM produk p
        WHERE p.id = $2

        ON CONFLICT (pesanan_id, produk_id)
        DO UPDATE SET
            qty = EXCLUDED.qty,
            catatan = EXCLUDED.catatan
        RETURNING id
    `

	err := tx.QueryRowContext(
		ctx,
		query,
		pesananID,
		produkID,
		quantity,
		catatan,
	).Scan(&detailID)

	if err != nil {
		fmt.Printf("ERROR INSERT PESANAN PRODUK: %v\n", err)
		fmt.Printf("pesananID: %d\n", pesananID)
		fmt.Printf("produkID: %d\n", produkID)
		fmt.Printf("quantity: %d\n", quantity)
		fmt.Printf("catatan: %s\n", catatan)

		return 0, err
	}

	fmt.Printf("Detail ID: %d\n", detailID)

	return detailID, nil
}

func (m PesananModel) UpdateTotalAmountTx(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
) error {
	query := `
        UPDATE pesanan
        SET
            total_amount = COALESCE((
                SELECT SUM(subtotal)
                FROM pesanan_produk
                WHERE pesanan_id = $1
            ), 0),
            updated_at = NOW()
        WHERE id = $1
    `

	_, err := tx.ExecContext(ctx, query, pesananID)
	return err
}

func (m ProdukModel) ReserveCartTx(
	ctx context.Context,
	tx *sql.Tx,
	pesananID int64,
	items []CartItem,
) (time.Time, error) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].ProdukID < items[j].ProdukID
	})

	var expiresAt time.Time

	err := tx.QueryRowContext(ctx, `
        SELECT NOW() + INTERVAL '5 minutes'
    `).Scan(&expiresAt)
	if err != nil {
		return time.Time{}, err
	}

	var conflicts []StockConflict

	// Tahap 1: Validasi stok semua produk.
	for _, item := range items {
		var stok int
		var nama string

		err := tx.QueryRowContext(ctx, `
            SELECT nama, stok
            FROM produk
            WHERE id = $1
            FOR UPDATE
        `, item.ProdukID).Scan(&nama, &stok)

		if err != nil {
			return time.Time{}, err
		}

		var reserved int

		err = tx.QueryRowContext(ctx, `
            SELECT COALESCE(SUM(quantity), 0)
            FROM reservasi_stok
            WHERE produk_id = $1
              AND status = 'active'
              AND expires_at > NOW()
        `, item.ProdukID).Scan(&reserved)

		if err != nil {
			return time.Time{}, err
		}

		available := stok - reserved
		if available < 0 {
			available = 0
		}

		requested := int(item.Quantity)

		if available < requested {
			conflicts = append(conflicts, StockConflict{
				ProdukID:  item.ProdukID,
				Nama:      nama,
				Requested: requested,
				Available: available,
				ReduceBy:  requested - available,
			})
		}
	}

	if len(conflicts) > 0 {
		return time.Time{}, &StockConflictError{
			Conflicts: conflicts,
		}
	}

	// Tahap 2: Semua stok tersedia, buat reservasi.
	for _, item := range items {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO reservasi_stok (
                pesanan_id,
                produk_id,
                quantity,
                expires_at
            )
            VALUES ($1, $2, $3, $4)
        `, pesananID, item.ProdukID, item.Quantity, expiresAt)

		if err != nil {
			return time.Time{}, err
		}
	}

	return expiresAt, nil
}
