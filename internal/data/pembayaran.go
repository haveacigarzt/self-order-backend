package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

type Pembayaran struct {
	ID                int64           `json:"id"`
	PesananID         int64           `json:"pesanan_id"`
	OrderID           string          `json:"order_id"`
	TransactionID     *string         `json:"transaction_id,omitempty"`
	PaymentType       *string         `json:"payment_type,omitempty"`
	TransactionStatus string          `json:"transaction_status"`
	FraudStatus       *string         `json:"fraud_status,omitempty"`
	GrossAmount       decimal.Decimal `json:"gross_amount"`

	StatusCode    *string `json:"status_code,omitempty"`
	StatusMessage *string `json:"status_message,omitempty"`

	TransactionTime *time.Time `json:"transaction_time,omitempty"`
	SettlementTime  *time.Time `json:"settlement_time,omitempty"`
	ExpiryTime      *time.Time `json:"expiry_time,omitempty"`

	PaymentDetails json.RawMessage `json:"payment_details"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MidtransNotification struct {
	OrderID           string `json:"order_id"`
	TransactionID     string `json:"transaction_id"`
	PaymentType       string `json:"payment_type"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	GrossAmount       string `json:"gross_amount"`
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	SignatureKey      string `json:"signature_key"`
}

type PembayaranModel struct {
	DB *sql.DB
}

func (m PembayaranModel) Insert(pembayaran *Pembayaran) error {
	query := `
		INSERT INTO pembayaran (
			pesanan_id,
			order_id,
			transaction_id,
			payment_type,
			transaction_status,
			fraud_status,
			gross_amount,
			status_code,
			status_message,
			transaction_time,
			settlement_time,
			expiry_time,
			payment_details
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13
		)
		RETURNING id, created_at, updated_at
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if len(pembayaran.PaymentDetails) == 0 {
		pembayaran.PaymentDetails = json.RawMessage(`{}`)
	}

	args := []any{
		pembayaran.PesananID,
		pembayaran.OrderID,
		pembayaran.TransactionID,
		pembayaran.PaymentType,
		pembayaran.TransactionStatus,
		pembayaran.FraudStatus,
		pembayaran.GrossAmount,
		pembayaran.StatusCode,
		pembayaran.StatusMessage,
		pembayaran.TransactionTime,
		pembayaran.SettlementTime,
		pembayaran.ExpiryTime,
		pembayaran.PaymentDetails,
	}

	return m.DB.QueryRowContext(ctx, query, args...).Scan(
		&pembayaran.ID,
		&pembayaran.CreatedAt,
		&pembayaran.UpdatedAt,
	)
}

func (m PembayaranModel) InsertTx(ctx context.Context, tx *sql.Tx, pembayaran *Pembayaran) error {
	query := `
		INSERT INTO pembayaran (
			pesanan_id,
			order_id,
			transaction_id,
			payment_type,
			transaction_status,
			fraud_status,
			gross_amount,
			status_code,
			status_message,
			transaction_time,
			settlement_time,
			expiry_time,
			payment_details
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13
		)
		RETURNING id, created_at, updated_at
	`

	if len(pembayaran.PaymentDetails) == 0 {
		pembayaran.PaymentDetails = json.RawMessage(`{}`)
	} else if !json.Valid(pembayaran.PaymentDetails) {
		return errors.New("invalid payment details JSON")
	}

	args := []any{
		pembayaran.PesananID,
		pembayaran.OrderID,
		pembayaran.TransactionID,
		pembayaran.PaymentType,
		pembayaran.TransactionStatus,
		pembayaran.FraudStatus,
		pembayaran.GrossAmount,
		pembayaran.StatusCode,
		pembayaran.StatusMessage,
		pembayaran.TransactionTime,
		pembayaran.SettlementTime,
		pembayaran.ExpiryTime,
		pembayaran.PaymentDetails,
	}

	return tx.QueryRowContext(ctx, query, args...).Scan(
		&pembayaran.ID,
		&pembayaran.CreatedAt,
		&pembayaran.UpdatedAt,
	)
}

func (m PembayaranModel) GetByOrderID(ctx context.Context,
	tx *sql.Tx, orderId string) (*Pembayaran, error) {
	query := `
        SELECT
            id,
            pesanan_id,
            order_id,
            transaction_id,
            payment_type,
            transaction_status,
            fraud_status,
            gross_amount,
            status_code,
            status_message,
            transaction_time,
            settlement_time,
            expiry_time,
            payment_details,
            created_at,
            updated_at
        FROM pembayaran
        WHERE order_id = $1
				FOR UPDATE
    `

	var pembayaran Pembayaran

	err := tx.QueryRowContext(ctx, query, orderId).Scan(
		&pembayaran.ID,
		&pembayaran.PesananID,
		&pembayaran.OrderID,
		&pembayaran.TransactionID,
		&pembayaran.PaymentType,
		&pembayaran.TransactionStatus,
		&pembayaran.FraudStatus,
		&pembayaran.GrossAmount,
		&pembayaran.StatusCode,
		&pembayaran.StatusMessage,
		&pembayaran.TransactionTime,
		&pembayaran.SettlementTime,
		&pembayaran.ExpiryTime,
		&pembayaran.PaymentDetails,
		&pembayaran.CreatedAt,
		&pembayaran.UpdatedAt,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &pembayaran, nil
}

func (m PembayaranModel) GetByIDForUpdateTX(
	ctx context.Context,
	tx *sql.Tx,
	id int64,
) (*Pembayaran, error) {
	query := `
		SELECT id, status
		FROM pembayaran
		WHERE id = $1
		FOR UPDATE
	`

	var pembayaran Pembayaran

	err := tx.QueryRowContext(ctx, query, id).Scan(
		&pembayaran.ID,
		&pembayaran.TransactionStatus,
	)

	if err != nil {
		return nil, err
	}

	return &pembayaran, nil
}

func (m PembayaranModel) UpdateByOrderID(ctx context.Context, tx *sql.Tx, pembayaran *Pembayaran) error {
	query := `
        UPDATE pembayaran
        SET
            transaction_id = $1,
            payment_type = $2,
            transaction_status = $3,
            fraud_status = $4,
            gross_amount = $5,
            status_code = $6,
            status_message = $7,
            payment_details = $8::jsonb,
            updated_at = NOW()
        WHERE order_id = $9
				AND (
						transaction_status <> 'settlement'
						OR $3 = 'settlement'
				)
    `

	result, err := tx.ExecContext(ctx, query,
		pembayaran.TransactionID,
		pembayaran.PaymentType,
		pembayaran.TransactionStatus,
		pembayaran.FraudStatus,
		pembayaran.GrossAmount,
		pembayaran.StatusCode,
		pembayaran.StatusMessage,
		string(pembayaran.PaymentDetails),
		pembayaran.OrderID,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		// Periksa apakah order_id memang tidak ditemukan
		// atau update diabaikan karena status sudah settlement.
		var exists bool

		err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (
            SELECT 1 FROM pembayaran WHERE order_id = $1
        )`,
			pembayaran.OrderID,
		).Scan(&exists)

		if err != nil {
			return err
		}

		if !exists {
			return ErrRecordNotFound
		}

		// Pembayaran sudah settlement, notifikasi lama diabaikan.
		return nil
	}

	return nil
}
