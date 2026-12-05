package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/justinas/nosurf"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

func (app *application) addPesananHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input data.PesananProdukInput

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	data.ValidatePesananProduk(v, &input)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	var token string
	newCookie := false

	cookie, err := r.Cookie("transaction_id")

	if err != nil && err != http.ErrNoCookie {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err == nil && cookie.Value != "" {
		token = cookie.Value
	} else {
		token, err = generateRandomString()
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		newCookie = true
	}

	ctx := r.Context()

	tx, err := app.models.Pesanan.DB.BeginTx(ctx, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	noMeja := r.PostForm.Get("no_meja")

	var pesananID int64

	// Cari atau buat pesanan.
	err = tx.QueryRowContext(ctx, `
    INSERT INTO pesanan (no_meja, id_transaksi)
    VALUES ($1, $2)
    ON CONFLICT (id_transaksi) DO NOTHING
    RETURNING id
`, noMeja, token).Scan(&pesananID)

	isNew := err == nil

	if err != nil && err != sql.ErrNoRows {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Jika pesanan sudah ada, ambil ID dan kunci row.
	if !isNew {
		var status string

		err = tx.QueryRowContext(ctx, `
        SELECT id, status
        FROM pesanan
        WHERE id_transaksi = $1
        FOR UPDATE
    `, token).Scan(&pesananID, &status)

		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		if status != "pending_payment" {
			app.badRequestResponse(w, r, errors.New("pesanan tidak dapat diubah"))
			return
		}
	}

	// Buat timeline awal.
	if isNew {
		_, err = tx.ExecContext(ctx, `
        INSERT INTO status_timeline (pesanan_id, status)
        VALUES ($1, 'pending_payment')
    `, pesananID)

		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	// Tambahkan produk atau increment quantity.
	var detailID int64

	err = tx.QueryRowContext(ctx, `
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
`, pesananID, *input.ProdukID, *input.Quantity, input.Catatan).Scan(&detailID)

	if err != nil {
		if err == sql.ErrNoRows {
			app.notFoundResponse(w, r)
			return
		}

		app.serverErrorResponse(w, r, err)
		return
	}

	// Hitung ulang total pesanan.
	_, err = tx.ExecContext(ctx, `
    UPDATE pesanan
    SET
        total_amount = (
            SELECT COALESCE(SUM(subtotal), 0)
            FROM pesanan_produk
            WHERE pesanan_id = $1
        ),
        updated_at = NOW()
    WHERE id = $1
`, pesananID)

	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Simpan semua perubahan.
	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if newCookie {
		http.SetCookie(w, &http.Cookie{
			Name:     "transaction_id",
			Value:    token,
			Path:     "/",
			MaxAge:   18000,
			HttpOnly: true,
			Secure:   false, //true if HTTPS/production
			SameSite: http.SameSiteLaxMode,
		})
	}

	redirectRoute := r.Header.Get("Redirect-Route")

	if redirectRoute != "" {
		http.Redirect(w, r, redirectRoute, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)
}

func (app *application) removePesananHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	produkId, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	cookie, err := r.Cookie("transaction_id")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			app.notFoundResponse(w, r)
			return
		}

		app.serverErrorResponse(w, r, err)
		return
	}

	token := cookie.Value

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksi(token)

	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.models.Pesanan.DeletePesananProduk(produkId, pesanan.ID)

	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	// err = app.writeJSON(w, http.StatusOK, envelope{"message": "pesanan produk successfully deleted"}, nil)
	// if err != nil {
	// 	app.serverErrorResponse(w, r, err)
	// }

	redirectRoute := r.Header.Get("Redirect-Route")

	if redirectRoute != "" {
		http.Redirect(w, r, redirectRoute, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)

}

func (app *application) showPembayaranHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input struct {
		Nama string
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Nama = app.readString(qs, "nama", "")

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = app.readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "nama", "-id", "-nama"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	// Ambil pesanan
	var pesananProduk *[]data.PesananProduk
	var total decimal.Decimal
	var totalQty uint16

	cookie, err := r.Cookie("transaction_id")
	if err == nil && cookie.Value != "" {
		pesananProduk, err = app.models.Pesanan.GetPesananProdukByIDTransaksi(cookie.Value)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		for i := range *pesananProduk {
			item := &(*pesananProduk)[i]
			total = total.Add(item.Subtotal)
			totalQty += item.Produk.Qty
		}
	} else {
		pesananProduk = &[]data.PesananProduk{}
		app.badRequestResponse(w, r, err)
		return
	}

	viewData := map[string]any{
		"NomorMeja": nomorMeja,
		"Total":     formatRupiah(total),
		"TotalQty":  totalQty,
		"CSRFToken": nosurf.Token(r),
	}

	// result, err := json.MarshalIndent(pesananProduk, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(string(result))

	templateName := "pembayaran"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) createPembayaranHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input data.PesananPembayaranInput

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	data.ValidatePesananPembayaran(v, &input)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	// fmt.Println(nomorMeja)
	// fmt.Printf("Nama Pemesan: %s\n", input.NamaPemesan)
	// if input.EmailPemesan != nil {
	// 	fmt.Printf("Email Pemesan: %s\n", *input.EmailPemesan)
	// } else {
	// 	fmt.Println("Email Pemesan: nil")
	// }
	// fmt.Printf("Metode Pembayaran: %s\n", input.MetodePembayaran)

	// Ambil pesanan
	cookie, err := r.Cookie("transaction_id")
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if cookie.Value == "" {
		app.badRequestResponse(w, r, errors.New("transaction_id cookie is empty"))
		return
	}

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksi(cookie.Value)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	pesananProduk, err := app.models.Pesanan.GetPesananProdukByIDTransaksi(cookie.Value)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	var totalItems int64

	items := make([]midtrans.ItemDetails, 0, len(*pesananProduk))

	for _, item := range *pesananProduk {
		price := item.HargaSaatPesan.IntPart()
		qty := int32(item.Produk.Qty)
		items = append(items, midtrans.ItemDetails{
			ID:    strconv.FormatInt(int64(item.Produk.ID), 10),
			Name:  item.Produk.Nama,
			Price: price,
			Qty:   qty,
		})
		totalItems += price * int64(qty)
	}

	fmt.Println("Total item:", totalItems)
	fmt.Println("Total pesanan:", pesanan.TotalAmount)

	//SAMPLE REQUEST START HERE
	fmt.Println("disini -1")

	err = godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	// 1. Initiate Snap client
	var s snap.Client

	s.New(
		os.Getenv("MIDTRANS_SERVER_KEY"),
		midtrans.Sandbox,
	)

	fmt.Println(os.Getenv("MIDTRANS_SERVER_KEY"))

	// Use to midtrans.Production if you want Production Environment (accept real transaction).
	orderID := fmt.Sprintf(
		"%d-%s",
		pesanan.ID,
		strings.ReplaceAll(uuid.NewString(), "-", ""),
	)

	// 2. Initiate Snap request param
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(pesanan.TotalAmount),
		},
		CreditCard: &snap.CreditCardDetails{
			Secure: true,
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: input.NamaPemesan,
			Email: *input.EmailPemesan,
		},
		Items: &items,
	}

	// 3. Execute request create Snap transaction to Midtrans Snap API
	snapResp, err := s.CreateTransaction(req)

	midtransErr, ok := err.(*midtrans.Error)

	if ok && midtransErr != nil {
		log.Printf("Midtrans error: %+v", midtransErr)
		app.serverErrorResponse(w, r, err)
		return
	}

	if snapResp == nil {
		app.serverErrorResponse(w, r, errors.New("midtrans returned empty response"))
		log.Println("Midtrans response nil")
		return
	}

	//save pembayaran ke db
	pembayaran := &data.Pembayaran{
		PesananID:         pesanan.ID,
		OrderID:           orderID,
		TransactionStatus: "pending",
		GrossAmount:       decimal.NewFromInt(int64(pesanan.TotalAmount)),
		PaymentDetails:    json.RawMessage(`{}`),
	}

	insertErr := app.models.Pembayaran.Insert(pembayaran)
	if insertErr != nil {
		app.serverErrorResponse(w, r, insertErr)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/meja/%d/pembayaran", nomorMeja))

	response := data.PembayaranResponse{
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"snap": response}, headers)

	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) midtransNotificationHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("midtrans weeeebhook")
	// 1. Initialize empty map
	var notificationPayload map[string]interface{}

	if err := json.NewDecoder(r.Body).Decode(&notificationPayload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	orderId, exists := notificationPayload["order_id"].(string)
	if !exists || orderId == "" {
		http.Error(w, "Invalid order_id", http.StatusBadRequest)
		return
	}

	transactionStatusResp, err := app.midtransClient.CheckTransaction(orderId)
	if err != nil {
		app.logger.Error("Failed to check Midtrans transaction",
			"order_id", orderId,
			"error", err.GetMessage(),
		)

		http.Error(w, "Failed to verify transaction", http.StatusInternalServerError)
		return
	}

	if transactionStatusResp == nil {
		http.Error(w, "Empty transaction response", http.StatusInternalServerError)
		return
	}

	responseJSON, marshalErr := json.Marshal(transactionStatusResp)
	if marshalErr != nil {
		fmt.Println("Marshal error:", marshalErr)
		return
	}

	var payload map[string]json.RawMessage

	if unmarshalErr := json.Unmarshal(responseJSON, &payload); unmarshalErr != nil {
		fmt.Println("Unmarshal error:", unmarshalErr)
		return
	}

	var notification data.MidtransNotification

	if err := json.Unmarshal(responseJSON, &notification); err != nil {
		fmt.Println("Unmarshal notification error:", err)
		return
	}

	excludedFields := map[string]bool{
		"order_id":           true,
		"transaction_id":     true,
		"payment_type":       true,
		"transaction_status": true,
		"fraud_status":       true,
		"gross_amount":       true,
		"status_code":        true,
		"status_message":     true,
		"signature_key":      true,
		"transaction_time":   true,
		"settlement_time":    true,
		"expiry_time":        true,
		"currency":           true,
		"merchant_id":        true,
	}

	details := make(map[string]json.RawMessage)

	for key, value := range payload {
		if !excludedFields[key] {
			details[key] = value
		}
	}

	// Ambil pembayaran dari DB
	pembayaran, dbErr := app.models.Pembayaran.GetByOrderID(notification.OrderID)
	if dbErr != nil {
		app.serverErrorResponse(w, r, dbErr)
		return
	}

	// Marshal payment details
	paymentDetails, marshalDetailsErr := json.Marshal(details)
	if marshalDetailsErr != nil {
		app.serverErrorResponse(w, r, marshalDetailsErr)
		return
	}

	// Convert gross amount
	grossAmount, decimalErr := decimal.NewFromString(notification.GrossAmount)
	if decimalErr != nil {
		app.serverErrorResponse(w, r, decimalErr)
		return
	}

	// Update pembayaran
	pembayaranNew := &data.Pembayaran{
		PesananID:         pembayaran.PesananID,
		OrderID:           notification.OrderID,
		TransactionID:     stringPtr(notification.TransactionID),
		PaymentType:       stringPtr(notification.PaymentType),
		TransactionStatus: notification.TransactionStatus,
		FraudStatus:       stringPtr(notification.FraudStatus),
		GrossAmount:       grossAmount,
		StatusCode:        stringPtr(notification.StatusCode),
		StatusMessage:     stringPtr(notification.StatusMessage),
		PaymentDetails:    paymentDetails,
	}

	updateErr := app.models.Pembayaran.UpdateByOrderID(pembayaranNew)
	if updateErr != nil {
		app.serverErrorResponse(w, r, updateErr)
		return
	}

	switch notification.TransactionStatus {
	case "settlement":
		// Pembayaran berhasil
		// Update pesanan menjadi paid

	case "capture":
		// Untuk kartu kredit, periksa fraud_status
		if notification.FraudStatus == "accept" {
			// Update pesanan menjadi paid
		}

	case "pending":
		// Pesanan tetap menunggu pembayaran

	case "deny", "expire", "cancel":
		// Pembayaran gagal
		// Pesanan tetap menunggu pembayaran
	}

	fmt.Printf("%+v\n", pembayaran)

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("ok"))
}
