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

	fmt.Println(nomorMeja)
	fmt.Printf("Nama Pemesan: %s\n", input.NamaPemesan)
	if input.EmailPemesan != nil {
		fmt.Printf("Email Pemesan: %s\n", *input.EmailPemesan)
	} else {
		fmt.Println("Email Pemesan: nil")
	}
	fmt.Printf("Metode Pembayaran: %s\n", input.MetodePembayaran)

	// Ambil pesanan
	var pesananProduk *[]data.PesananProduk
	var total decimal.Decimal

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
		}
	} else {
		pesananProduk = &[]data.PesananProduk{}
		app.badRequestResponse(w, r, err)
		return
	}

	items := make([]midtrans.ItemDetails, 0, len(*pesananProduk))

	for _, item := range *pesananProduk {
		items = append(items, midtrans.ItemDetails{
			ID:    strconv.FormatInt(int64(item.Produk.ID), 10),
			Name:  item.Produk.Nama,
			Price: item.HargaSaatPesan.IntPart(),
			Qty:   int32(item.Produk.Qty),
		})
	}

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
	orderID := strings.ReplaceAll(uuid.NewString(), "-", "")

	// 2. Initiate Snap request param
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: total.IntPart(),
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
		return
	}

	if snapResp == nil {
		log.Println("Midtrans response nil")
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
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("ok"))
}
