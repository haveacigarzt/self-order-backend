package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"
	"unicode/utf8"

	"github.com/lib/pq"
	"selforder.pramana.net/internal/validator"
)

type Produk struct {
	ID                     int64          `json:"id"`
	GrupID                 int64          `json:"grup_id"`
	Nama                   string         `json:"nama"`
	Slug                   string         `json:"slug"`
	Deskripsi              string         `json:"deskripsi"`
	Harga                  uint32         `json:"harga"`
	HargaAwal              uint32         `json:"harga_awal"`
	Diskon                 uint32         `json:"diskon"`
	Terjual                uint32         `json:"terjual"`
	EstimasiWaktuPembuatan uint32         `json:"estimasi_waktu_pembuatan"`
	HargaFormatted         string         `json:"harga_formatted"`
	HargaAwalFormatted     string         `json:"harga_awal_formatted"`
	TerjualFormatted       string         `json:"terjual_formatted"`
	Stok                   uint16         `json:"stok"`
	CreatedAt              time.Time      `json:"-"`
	UpdatedAt              time.Time      `json:"-"`
	Version                int32          `json:"version"`
	GrupNama               string         `json:"grup_nama,omitempty"`
	Qty                    uint16         `json:"qty"`
	Catatan                string         `json:"catatan"`
	Gambar                 []ProdukGambar `json:"gambar"`
	Ranking                int            `json:"ranking"`
	RankingTerbaru         int            `json:"ranking_terbaru"`
	MaksimalOrderProduk    int16          `json:"maksimal_order_produk"`
	DeletedAt              sql.NullTime   `json:"-"`
	ProdukTerkaitIDs       []int64        `json:"produk_terkait"`
}

type ProdukGambar struct {
	FilePath string `json:"filepath"`
	Urutan   int16  `json:"urutan"`
}

type ProdukGroup struct {
	GrupID       int64
	GrupNama     string
	JumlahProduk int32
	Produk       []*Produk
}

type ProdukStokUpdate struct {
	Stok uint16 `json:"stok"`
}

func ValidateProduk(v *validator.Validator, produk *Produk) {
	v.Check(produk.GrupID != 0, "grup_id", "must be provided")
	v.Check(produk.GrupID > 0, "grup_id", "must be a positive integer")

	v.Check(produk.Nama != "", "nama", "must be provided")
	v.Check(utf8.RuneCountInString(produk.Nama) <= 100, "nama", "must not be more than 100 characters long")

	v.Check(produk.Slug != "", "slug", "must be provided")
	v.Check(utf8.RuneCountInString(produk.Slug) <= 120, "slug", "must not be more than 120 characters long")

	v.Check(produk.Deskripsi != "", "deskripsi", "must be provided")
	v.Check(utf8.RuneCountInString(produk.Deskripsi) <= 255, "deskripsi", "must not be more than 255 characters long")

	v.Check(produk.Harga > 0, "harga", "must be a positive integer")
	v.Check(produk.Harga <= 2000000, "harga", "must not be more than 2000000")
	v.Check(produk.HargaAwal > 0, "harga_awal", "must be a positive integer")
	v.Check(produk.HargaAwal <= 2000000, "harga_awal", "must not be more than 2000000")

	v.Check(produk.Diskon <= 95, "diskon", "must not be more than 95")
	v.Check(produk.EstimasiWaktuPembuatan > 0, "estimasi_waktu_pembuatan", "must be a positive integer")
	v.Check(produk.EstimasiWaktuPembuatan <= 100, "estimasi_waktu_pembuatan", "must not be more than 100")

	v.Check(produk.MaksimalOrderProduk >= 0, "maksimal_order_produk", "must be a positive integer")
	v.Check(produk.MaksimalOrderProduk <= 100, "maksimal_order_produk", "must not be more than 100")

	v.Check(produk.Stok <= 30000, "stok", "must not be more than 30000")

	v.Check(len(produk.ProdukTerkaitIDs) <= 100, "produk_terkait", "must not contain more than 100 products")

	seen := make(map[int64]bool)

	for _, id := range produk.ProdukTerkaitIDs {
		v.Check(id > 0, "produk_terkait", "must contain positive product IDs")
		v.Check(id != produk.ID, "produk_terkait", "cannot be related to itself")
		v.Check(!seen[id], "produk_terkait", "must not contain duplicate product IDs")

		seen[id] = true
	}
}

func ValidateProdukStokUpdate(v *validator.Validator, stok uint16) {
	v.Check(stok > 0, "stok", "must be a positive integer")
	v.Check(stok <= 30000, "stok", "must not be more than 30000")
}

// Define a MovieModel struct type which wraps a sql.DB connection pool.
type ProdukModel struct {
	DB *sql.DB
}

// Add a placeholder method for inserting a new record in the movies table.
func (m ProdukModel) Insert(produk *Produk) error {
	query := `
	INSERT INTO produk (nama, deskripsi, grup_id, slug, stok, harga, harga_awal, diskon, estimasi_waktu_pembuatan)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	RETURNING id, created_at, version`

	args := []any{produk.Nama, produk.Deskripsi, produk.GrupID, produk.Slug, produk.Stok, produk.Harga, produk.HargaAwal, produk.Diskon, produk.EstimasiWaktuPembuatan}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return m.DB.QueryRowContext(ctx, query, args...).Scan(&produk.ID, &produk.CreatedAt, &produk.Version)
}

// Add a placeholder method for fetching a specific record from the movies table.
func (m ProdukModel) Get(slug string) (*Produk, error) {
	if slug == "" {
		return nil, ErrRecordNotFound
	}

	query := `
	SELECT p.id, p.created_at, p.nama, p.deskripsi, p.grup_id, gp.nama AS grup_nama, p.slug, p.stok, p.harga, p.diskon, p.harga_awal, p.estimasi_waktu_pembuatan, p.maksimal_order_produk, p.deleted_at, p.version
	FROM produk p JOIN grup_produk gp ON p.grup_id = gp.id
	WHERE p.slug = $1`

	var produk Produk

	produk.ProdukTerkaitIDs = make([]int64, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, slug).Scan(
		&produk.ID,
		&produk.CreatedAt,
		&produk.Nama,
		&produk.Deskripsi,
		&produk.GrupID,
		&produk.GrupNama,
		&produk.Slug,
		&produk.Stok,
		&produk.Harga,
		&produk.Diskon,
		&produk.HargaAwal,
		&produk.EstimasiWaktuPembuatan,
		&produk.MaksimalOrderProduk,
		&produk.DeletedAt,
		&produk.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	queryTerkait := `
    SELECT
        CASE
            WHEN produk_id_a = $1 THEN produk_id_b
            ELSE produk_id_a
        END
    FROM produk_terkait
    WHERE produk_id_a = $1
       OR produk_id_b = $1
`

	rows, err := m.DB.QueryContext(ctx, queryTerkait, produk.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		produk.ProdukTerkaitIDs = append(
			produk.ProdukTerkaitIDs,
			id,
		)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Otherwise, return a pointer to the Movie struct.
	return &produk, nil
}

func (m ProdukModel) GetById(id int64) (*Produk, error) {
	if id == 0 {
		return nil, ErrRecordNotFound
	}

	query := `
	SELECT p.id, p.created_at, p.nama, p.deskripsi, p.grup_id, gp.nama AS grup_nama, p.slug, p.stok, p.harga, p.maksimal_order_produk, p.version
	FROM produk p JOIN grup_produk gp ON p.grup_id = gp.id
	WHERE p.id = $1`

	var produk Produk

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, id).Scan(
		&produk.ID,
		&produk.CreatedAt,
		&produk.Nama,
		&produk.Deskripsi,
		&produk.GrupID,
		&produk.GrupNama,
		&produk.Slug,
		&produk.Stok,
		&produk.Harga,
		&produk.MaksimalOrderProduk,
		&produk.Version,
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
	return &produk, nil
}

func (m ProdukModel) GetBrief(slug string) (*Produk, error) {
	if slug == "" {
		return nil, ErrRecordNotFound
	}

	query := `
	SELECT id, nama, deskripsi, slug, stok, harga
	FROM produk
	WHERE slug = $1`

	var produk Produk

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, slug).Scan(
		&produk.ID,
		&produk.Nama,
		&produk.Deskripsi,
		&produk.Slug,
		&produk.Stok,
		&produk.Harga,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &produk, nil
}

func (m ProdukModel) ExistsByNama(nama string, excludeID int64) (bool, error) {
	query := `
        SELECT EXISTS (
            SELECT 1
            FROM produk
            WHERE LOWER(TRIM(nama)) = LOWER(TRIM($1))
            AND id <> $2
        )
    `

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var exists bool

	err := m.DB.QueryRowContext(ctx, query, nama, excludeID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (m ProdukModel) Update(produk *Produk) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
	UPDATE produk
	SET nama = $1, deskripsi = $2, grup_id = $3, slug = $4, stok = $5, harga = $6, harga_awal = $7, diskon = $8, estimasi_waktu_pembuatan = $9, maksimal_order_produk = $10, version = version + 1, updated_at = now()
	WHERE id = $11 AND version = $12
	RETURNING version`

	args := []any{
		produk.Nama,
		produk.Deskripsi,
		produk.GrupID,
		produk.Slug,
		produk.Stok,
		produk.Harga,
		produk.HargaAwal,
		produk.Diskon,
		produk.EstimasiWaktuPembuatan,
		produk.MaksimalOrderProduk,
		produk.ID,
		produk.Version,
	}

	err = tx.QueryRowContext(ctx, query, args...).Scan(&produk.Version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEditConflict
		}
		return err
	}

	// Hapus relasi yang tidak lagi dipilih
	query = `
    DELETE FROM produk_terkait
    WHERE produk_id_a = $1
    AND NOT (produk_id_b = ANY($2::bigint[]))
`

	_, err = tx.ExecContext(ctx, query, produk.ID, pq.Array(produk.ProdukTerkaitIDs))
	if err != nil {
		return err
	}

	// Tambahkan relasi baru
	query = `
    INSERT INTO produk_terkait (produk_id_a, produk_id_b)
    SELECT $1, id
    FROM unnest($2::bigint[]) AS id
    ON CONFLICT (produk_id_a, produk_id_b) DO NOTHING
`

	_, err = tx.ExecContext(ctx, query, produk.ID, pq.Array(produk.ProdukTerkaitIDs))
	if err != nil {
		return err
	}

	// 4. Commit seluruh perubahan
	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil

}

func (m ProdukModel) UpdateStok(id int64, stok uint16, version int32) error {
	query := `
	UPDATE produk
	SET stok = $1, version = version + 1, updated_at = now()
	WHERE id = $2 AND version = $3
	RETURNING version`

	args := []any{
		stok, id, version,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}
	return nil

}

func (m ProdukModel) UpdateStokByPesananIDTX(
	ctx context.Context,
	tx *sql.Tx,
	reservasiStok []ReservasiStok,
) error {

	query := `
        UPDATE produk
        SET stok = stok - $1, terjual = terjual + $1,
            updated_at = NOW()
        WHERE id = $2
          AND stok >= $1
    `

	for _, r := range reservasiStok {
		result, err := tx.ExecContext(
			ctx,
			query,
			r.Quantity,
			r.ProdukID,
		)
		if err != nil {
			return err
		}

		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}

		if affected == 0 {
			return fmt.Errorf(
				"stok produk ID %d tidak mencukupi atau produk tidak ditemukan",
				r.ProdukID,
			)
		}
	}

	return nil
}

func (m ProdukModel) GetByReservasiListForUpdateTX(
	ctx context.Context,
	tx *sql.Tx,
	reservasiStok []ReservasiStok,
) error {

	query := `
        SELECT id
        FROM produk
        WHERE id = $1
        FOR UPDATE
    `

	// Urutkan berdasarkan ProdukID untuk mengurangi risiko deadlock.
	sort.Slice(reservasiStok, func(i, j int) bool {
		return reservasiStok[i].ProdukID < reservasiStok[j].ProdukID
	})

	for _, reservasi := range reservasiStok {
		var produkID int64

		err := tx.QueryRowContext(
			ctx,
			query,
			reservasi.ProdukID,
		).Scan(&produkID)

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrRecordNotFound
			}

			return err
		}
	}

	return nil
}

// Add a placeholder method for deleting a specific record from the movies table.
func (m ProdukModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `
	DELETE FROM produk
	WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.DB.ExecContext(ctx, query, id)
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

func (m ProdukModel) GetAllByGroup(nama string, filters Filters, isGroup bool) ([]*Produk, Metadata, error) {
	orderBy := ""

	if isGroup {
		orderBy = "grup_urutan ASC, "
	}

	query := fmt.Sprintf(`
    WITH ranked_produk AS (
        SELECT
            count(*) OVER() AS total_records,
            ROW_NUMBER() OVER (
                ORDER BY p.terjual DESC, p.id ASC
            ) AS ranking,
            ROW_NUMBER() OVER (
                ORDER BY p.created_at DESC, p.id ASC
            ) AS ranking_terbaru,
            p.id,
            p.created_at,
            p.nama,
            p.deskripsi,
            p.grup_id,
            gp.nama AS grup_nama,
            gp.urutan AS grup_urutan,
            p.slug,
            p.stok,
            p.harga,
            p.harga_awal,
            p.diskon,
            p.maksimal_order_produk,
            p.terjual,
            p.version
        FROM produk p
        JOIN grup_produk gp ON p.grup_id = gp.id
    )
    SELECT *
    FROM ranked_produk
    WHERE (
        nama ILIKE '%%' || $1 || '%%'
        OR $1 = ''
    )
    ORDER BY %s%s %s, id ASC
    LIMIT $2 OFFSET $3`,
		orderBy,
		filters.sortColumn(),
		filters.sortDirection(),
	)

	// fmt.Printf("FINAL QUERY:\n%s\n", query)
	// fmt.Printf("ORDER BY: %q\n", orderBy)
	// fmt.Printf("SORT COLUMN: %q\n", filters.sortColumn())
	// fmt.Printf("SORT DIRECTION: %q\n", filters.sortDirection())
	// fmt.Printf("SEARCH: %q\n", nama)

	// fmt.Println(query)
	// fmt.Println(nama)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{nama, filters.limit(), filters.offset()}

	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}

	defer rows.Close()

	totalRecords := 0
	produkList := []*Produk{}

	for rows.Next() {
		var produk Produk
		var grupUrutan int32

		err := rows.Scan(
			&totalRecords,
			&produk.Ranking,
			&produk.RankingTerbaru,
			&produk.ID,
			&produk.CreatedAt,
			&produk.Nama,
			&produk.Deskripsi,
			&produk.GrupID,
			&produk.GrupNama,
			&grupUrutan,
			&produk.Slug,
			&produk.Stok,
			&produk.Harga,
			&produk.HargaAwal,
			&produk.Diskon,
			&produk.MaksimalOrderProduk,
			&produk.Terjual,
			&produk.Version,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		produkList = append(produkList, &produk)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, filters.Page, filters.PageSize)

	return produkList, metadata, nil
}

func (m ProdukModel) GetAllIDAndName(exceptID int64) ([]*Produk, error) {

	query := "SELECT id, nama FROM produk WHERE id <> $1"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query, exceptID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	produkList := []*Produk{}

	for rows.Next() {
		var produk Produk

		err := rows.Scan(
			&produk.ID,
			&produk.Nama,
		)
		if err != nil {
			return nil, err
		}

		produkList = append(produkList, &produk)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return produkList, nil
}

func (m ProdukModel) GetAll(nama string, filter Filters) ([]*Produk, Metadata, error) {
	query := fmt.Sprintf(`
    SELECT count(*) OVER(), id, created_at, nama, deskripsi,
           grup_id, slug, stok, harga, version
    FROM produk
    WHERE
        ($1 = '' OR to_tsvector('simple', nama) @@ plainto_tsquery('simple', $1))
        AND ($2 = 0 OR grup_id = $2)
    ORDER BY %s %s
`, filter.sortColumn(), filter.sortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query, nama, filter.GrupID)
	if err != nil {
		return nil, Metadata{}, err
	}

	defer rows.Close()

	totalRecords := 0
	produkList := []*Produk{}

	for rows.Next() {
		var produk Produk

		err := rows.Scan(
			&totalRecords,
			&produk.ID,
			&produk.CreatedAt,
			&produk.Nama,
			&produk.Deskripsi,
			&produk.GrupID,
			&produk.Slug,
			&produk.Stok,
			&produk.Harga,
			&produk.Version,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		produkList = append(produkList, &produk)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetadata(totalRecords, 0, 1)

	return produkList, metadata, nil
}

func (m ProdukModel) GetAllGrupProduk() ([]*ProdukGroup, error) {
	query := `
    SELECT
        gp.id,
        gp.nama,
        COUNT(p.id) AS jumlah_produk
    FROM grup_produk gp
    LEFT JOIN produk p ON p.grup_id = gp.id
    GROUP BY gp.id, gp.nama, gp.urutan
    ORDER BY gp.urutan ASC
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grupProduk := []*ProdukGroup{}

	for rows.Next() {
		var grup ProdukGroup

		err := rows.Scan(
			&grup.GrupID,
			&grup.GrupNama,
			&grup.JumlahProduk,
		)
		if err != nil {
			return nil, err
		}

		grupProduk = append(grupProduk, &grup)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return grupProduk, nil
}
