package main

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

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

	ctx := r.Context()
	tx, err := app.models.Pesanan.DB.BeginTx(ctx, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	var token string
	newCookie := false
	var pesananID int64

	tokenTail, err := generateRandomStringShort()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	cookie, err := r.Cookie("transaction_id")

	if err != nil && err != http.ErrNoCookie {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err == nil && cookie.Value != "" {
		token = cookie.Value
		pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(strconv.Itoa(nomorMeja) + "-" + token)
		if err != nil {
			switch {
			case errors.Is(err, data.ErrRecordNotFound):
				// Data pesanan tidak ditemukan.
				// Misalnya, buat pesanan baru.

				idTransaksi := strconv.Itoa(nomorMeja) + "-" + token + "-" + tokenTail

				pesananID, err = app.models.Pesanan.InsertTx(ctx, tx, nomorMeja, idTransaksi)
				if err != nil {
					app.serverErrorResponse(w, r, err)
					return
				}

				err = app.models.Pesanan.InsertStatusTimelineTX(
					ctx,
					tx,
					pesananID,
					"pending_payment",
					"customer",
				)
				if err != nil {
					app.serverErrorResponse(w, r, err)
					return
				}

			default:
				app.serverErrorResponse(w, r, err)
				return
			}
		} else {
			pesananID = pesanan.ID
		}

		result, err := json.MarshalIndent(pesanan, "", "  ")
		if err != nil {
			log.Println(err)
			return
		}

		fmt.Println(string(result))
		//cek jika pesanan ada atau tidak

	} else {
		token, err = generateRandomString()
		newCookie = true
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		idTransaksi := strconv.Itoa(nomorMeja) + "-" + token + "-" + tokenTail

		pesananID, err = app.models.Pesanan.InsertTx(ctx, tx, nomorMeja, idTransaksi)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		err = app.models.Pesanan.InsertStatusTimelineTX(
			ctx,
			tx,
			pesananID,
			"pending_payment",
			"customer",
		)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	produk, err := app.models.Produk.GetById(*input.ProdukID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	if *input.Quantity > int(produk.MaksimalOrderProduk) {
		app.badRequestResponse(w, r, errors.New("melampaui batas maksimal order"))
		return
	}

	if *input.Quantity > int(produk.Stok) {
		app.badRequestResponse(w, r, errors.New("stok produk tidak mencukupi"))
		return
	}

	_, err = app.models.Pesanan.InsertOrUpdatePesananProdukTx(ctx, tx, pesananID, *input.ProdukID, *input.Quantity, *input.Catatan)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.models.Pesanan.UpdateTotalAmountTx(
		ctx,
		tx,
		pesananID,
	)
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
		cookie = &http.Cookie{
			Name:     "transaction_id",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
		}
	}

	cookie.MaxAge = 18000
	cookie.Path = "/"
	cookie.Expires = time.Now().Add(5 * time.Hour)

	http.SetCookie(w, cookie)

	redirectRoute := r.Header.Get("Redirect-Route")

	if redirectRoute != "" {
		http.Redirect(w, r, redirectRoute, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)
}

func (app *application) removePesananHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}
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
	id_transaksi := strconv.Itoa(nomorMeja) + "-" + token

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(id_transaksi)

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

func (app *application) reducePesananHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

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

	var input data.PesananProdukReduce

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	data.ValidatePesananProdukReduce(v, &input)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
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

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(strconv.Itoa(nomorMeja) + "-" + token)

	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	qtyAfter, totalAmount, err := app.models.Pesanan.ReducePesananProduk(produkId, pesanan.ID, *input.ReduceBy)

	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	response := map[string]any{
		"status":       "OK",
		"produk_id":    produkId,
		"qty_after":    qtyAfter,
		"total_amount": formatRupiah(totalAmount),
	}

	if err := app.writeJSON(w, http.StatusOK, response, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) showPembayaranHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("masuk 0")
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
	input.Filters.PageSize = app.readInt(qs, "page_size", 100, v)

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
	produkQty := make(map[int64]uint16)
	produkCatatan := make(map[int64]string)

	cookie, err := r.Cookie("transaction_id")
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if cookie.Value == "" {
		app.badRequestResponse(w, r, errors.New("transaction_id cookie is empty"))
		return
	}

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(strconv.Itoa(nomorMeja) + "-" + cookie.Value)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	ctx := r.Context()

	tx, err := app.models.Produk.DB.BeginTx(ctx, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	// 1. Lock pesanan agar request checkout bersamaan terserialisasi.

	// 2. Periksa reservasi aktif dalam transaksi yang sama.
	reservasi, err := app.models.ReservasiStok.GetActiveTx(
		ctx,
		tx,
		pesanan.ID,
	)
	if len(reservasi) == 0 {
		http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)
		return
	}
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	expires := reservasi[0].ExpiresAt

	// 5. Simpan seluruh perubahan.
	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	produkList, _, err := app.models.Produk.GetAllByGroup(input.Nama, input.Filters, true)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// fmt.Printf("Panjang ProdukList: %d", len(produkList))

	// Kumpulkan ID produk
	produkIDs := make([]int64, 0, len(produkList))

	for _, produk := range produkList {
		produkIDs = append(produkIDs, produk.ID)
	}

	// Ambil seluruh gambar sekaligus
	gambarMap, err := app.models.Gambar.GetAllByProdukIDs(produkIDs)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Masukkan gambar ke setiap produk
	for i := range produkList {
		produkList[i].Gambar = buildProdukGambar(
			gambarMap[produkList[i].ID],
		)
	}

	pesananProduk, err = app.models.Pesanan.GetPesananProdukByPesananID(pesanan.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if pesananProduk == nil || len(*pesananProduk) == 0 {
		app.badRequestResponse(w, r, errors.New("keranjang masih kosong"))
		return
	}
	for i := range *pesananProduk {
		item := &(*pesananProduk)[i]
		total = total.Add(item.Subtotal)
		totalQty += item.Produk.Qty
		produkQty[item.Produk.ID] = item.Produk.Qty
		produkCatatan[item.Produk.ID] = item.Produk.Catatan
		for _, produk := range produkList {
			if item.Produk.ID == produk.ID {
				item.Produk.Gambar = produk.Gambar
				break
			}
		}
	}

	result, err := json.MarshalIndent(pesananProduk, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))
	// fmt.Println(pesanan.ID)
	// return

	if pesanan.Status != "pending_payment" {
		app.badRequestResponse(w, r, errors.New("transaction already paid"))
		return
	}

	viewData := map[string]any{
		"NomorMeja":     nomorMeja,
		"Total":         formatRupiah(decimal.NewFromFloat(pesanan.TotalAmount)),
		"CSRFToken":     nosurf.Token(r),
		"Expires":       expires,
		"TotalQty":      totalQty,
		"PesananProduk": pesananProduk,
		"PesananID":     pesanan.ID,
	}

	templateName := "pembayaran"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) showPembayaranFetchHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("masuk")
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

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
	input.Filters.PageSize = app.readInt(qs, "page_size", 100, v)

	input.Filters.Sort = app.readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "nama", "-id", "-nama"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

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

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(strconv.Itoa(nomorMeja) + "-" + cookie.Value)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if pesanan.Status != "pending_payment" {
		app.badRequestResponse(w, r, errors.New("transaction already paid"))
		return
	}

	ctx := r.Context()

	tx, err := app.models.Produk.DB.BeginTx(ctx, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	// 1. Lock pesanan agar request checkout bersamaan terserialisasi.
	var status string

	err = tx.QueryRowContext(ctx, `
    SELECT status
    FROM pesanan
    WHERE id = $1
    FOR UPDATE
`, pesanan.ID).Scan(&status)

	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Pastikan pesanan masih menunggu pembayaran.
	if status != "pending_payment" {
		app.badRequestResponse(w, r, errors.New("pesanan tidak dapat dibayar"))
		return
	}

	// 2. Periksa reservasi aktif dalam transaksi yang sama.
	reservasi, err := app.models.ReservasiStok.GetActiveTx(
		ctx,
		tx,
		pesanan.ID,
	)

	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if len(reservasi) == 0 {
		// 3. Belum ada reservasi aktif, buat reservasi baru.
		pesananProduk, err := app.models.Pesanan.GetPesananProduk(pesanan.ID)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		cartItems := data.ToCartItems(pesananProduk)

		_, err = app.models.Produk.ReserveCartTx(
			ctx,
			tx,
			pesanan.ID,
			cartItems,
		)
		if err != nil {
			var stockErr *data.StockConflictError

			if errors.As(err, &stockErr) {
				// Rollback sebelum mengirim response.
				if rollbackErr := tx.Rollback(); rollbackErr != nil {
					app.logger.Error("gagal rollback transaksi", "error", rollbackErr)
				}

				response := map[string]any{
					"status":  "insufficient_stock",
					"message": "Stok beberapa produk tidak mencukupi.",
					"errors":  stockErr.Conflicts,
				}

				if err := app.writeJSON(w, http.StatusConflict, response, nil); err != nil {
					app.serverErrorResponse(w, r, err)
				}

				return
			}

			app.serverErrorResponse(w, r, err)
			return
		}
	}

	// 5. Simpan seluruh perubahan.
	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// result, err := json.MarshalIndent(pesananProduk, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(string(result))
	// fmt.Println(pesanan.ID)
	// return

	response := map[string]any{
		"status":  "OK",
		"message": "Berhasil membuat pembayaran",
		"url":     fmt.Sprintf("/meja/%d/pembayaran", nomorMeja),
	}

	if err := app.writeJSON(w, http.StatusOK, response, nil); err != nil {
		app.serverErrorResponse(w, r, err)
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

	id_transaksi := strconv.Itoa(nomorMeja) + "-" + cookie.Value

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/meja/%d/pembayaran", nomorMeja))

	pesanan, err := app.models.Pesanan.GetPesananByIDTransaksiPending(id_transaksi)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if pesanan.Status != "pending_payment" {
		app.badRequestResponse(w, r, errors.New("transaction already paid"))
		return
	}

	reservasi, err := app.models.ReservasiStok.GetReservasiStokActive(pesanan.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if len(reservasi) == 0 {
		response := map[string]any{
			"status":  "Not Found",
			"message": "Berhasil membuat pembayaran",
			"url":     fmt.Sprintf("/meja/%d/pembayaran", nomorMeja),
		}

		if err := app.writeJSON(w, http.StatusNotFound, response, nil); err != nil {
			app.serverErrorResponse(w, r, err)
		}
	}

	pesananProduk, err := app.models.Pesanan.GetPesananProdukByPesananID(pesanan.ID)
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

	// fmt.Println(os.Getenv("MIDTRANS_SERVER_KEY"))

	// Use to midtrans.Production if you want Production Environment (accept real transaction).
	orderID := fmt.Sprintf(
		"%d-%s",
		pesanan.ID,
		strings.ReplaceAll(uuid.NewString(), "-", ""),
	)

	remaining := time.Until(reservasi[0].ExpiresAt)

	duration := int64(math.Ceil(remaining.Minutes()))

	if duration <= 0 {
		app.badRequestResponse(w, r, errors.New("reservasi stok sudah kedaluwarsa"))
		return
	}

	// 2. Initiate Snap request param
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(pesanan.TotalAmount),
		},
		Expiry: &snap.ExpiryDetails{
			StartTime: time.Now().Format("2006-01-02 15:04:05 -0700"),
			Unit:      "minute",
			Duration:  duration,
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

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	tx, txErr := app.models.DB.BeginTx(ctx, nil)
	if txErr != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	insertErr := app.models.Pembayaran.InsertTx(ctx, tx, pembayaran)
	if insertErr != nil {
		app.serverErrorResponse(w, r, insertErr)
		return
	}

	updateErr := app.models.Pesanan.UpdateKetTx(
		ctx, tx,
		pesanan.ID,
		input.NamaPemesan,
		*input.EmailPemesan,
	)

	if updateErr != nil {
		app.serverErrorResponse(w, r, updateErr)
		return
	}

	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	response := data.PembayaranResponse{
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
		PesananID:   pesanan.ID,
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

	signature := sha512.Sum512([]byte(
		notification.OrderID +
			notification.StatusCode +
			notification.GrossAmount +
			os.Getenv("MIDTRANS_SERVER_KEY"),
	))

	expectedSignature := hex.EncodeToString(signature[:])

	if !strings.EqualFold(expectedSignature, notification.SignatureKey) {
		app.errorResponse(w, r, http.StatusUnauthorized, "Invalid signature")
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

	fmt.Println("masuk 1")

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	tx, txErr := app.models.DB.BeginTx(ctx, nil)
	if txErr != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	// Ambil pembayaran dari DB
	pembayaran, dbErr := app.models.Pembayaran.GetByOrderID(ctx, tx, notification.OrderID)
	if dbErr != nil {
		if errors.Is(dbErr, data.ErrRecordNotFound) {
			// Pembayaran tidak ditemukan.
			// Catat sebagai transaksi yang tidak dikenal.
			app.serverErrorResponse(w, r, dbErr)
			return
		}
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

	if !grossAmount.Equal(pembayaran.GrossAmount) {
		app.errorResponse(w, r, http.StatusBadRequest, "Invalid gross amount")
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

	// Lock baris pesanan
	pesanan, dbErr := app.models.Pesanan.GetByIDForUpdateTX(
		ctx, tx, pembayaran.PesananID,
	)
	if dbErr != nil {
		app.serverErrorResponse(w, r, dbErr)
		return
	}

	fmt.Println("masuk 6")

	// Lock baris reservasi_stok
	reservasiStok, dbErr := app.models.ReservasiStok.GetByPesananIDForUpdateTX(
		ctx, tx, pesanan.ID,
	)
	if dbErr != nil {
		app.serverErrorResponse(w, r, dbErr)
		return
	}

	// Lock baris produk
	dbErr = app.models.Produk.GetByReservasiListForUpdateTX(
		ctx, tx, *reservasiStok,
	)
	if dbErr != nil {
		app.serverErrorResponse(w, r, dbErr)
		return
	}

	fmt.Println("masuk 7")

	updateErr := app.models.Pembayaran.UpdateByOrderID(ctx, tx, pembayaranNew)
	if updateErr != nil {
		app.serverErrorResponse(w, r, updateErr)
		return
	}
	fmt.Println("masuk 8")

	// Tentukan apakah pembayaran berhasil
	paymentSuccess := false

	switch notification.TransactionStatus {
	case "settlement":
		paymentSuccess = true

	case "capture":
		paymentSuccess = notification.FraudStatus == "accept"

	case "pending", "deny", "expire", "cancel":
		// Tidak mengubah status pesanan

	default:
		log.Printf("Unknown Midtrans transaction status: %s",
			notification.TransactionStatus)
	}

	// Update pesanan jika pembayaran berhasil
	if paymentSuccess {
		// 1. Validasi dan konversi reservasi menjadi stok terjual.
		fmt.Println(pesanan.ID)
		dbErr := app.models.ReservasiStok.UpdateStatusTx(
			ctx, tx, pesanan.ID, "converted",
		)
		if dbErr != nil {
			app.serverErrorResponse(w, r, dbErr)
			return
		}
		fmt.Println("masuk 9")

		// 2. Kurangi stok produk.
		dbErr = app.models.Produk.UpdateStokByPesananIDTX(
			ctx, tx, *reservasiStok,
		)
		if dbErr != nil {
			app.serverErrorResponse(w, r, dbErr)
			return
		}
		fmt.Println("masuk 10")

		// 3. Update status pesanan.
		dbErr = app.models.Pesanan.Update(
			ctx, tx, pesanan.ID, "paid",
		)
		if dbErr != nil {
			app.serverErrorResponse(w, r, dbErr)
			return
		}
		fmt.Println("masuk 10")

		// 4. Catat timeline.
		dbErr = app.models.Pesanan.InsertStatusTimelineTX(
			ctx, tx, pesanan.ID, "paid", "system",
		)
		if dbErr != nil {
			app.serverErrorResponse(w, r, dbErr)
			return
		}
		fmt.Println("masuk 11")
	}

	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// bikin data untuk websocket "new-order"

	var inputSearch struct {
		Nama string
		data.Filters
	}

	inputSearch.Nama = ""
	inputSearch.Filters.GrupID = 1
	inputSearch.Filters.Sort = "-stok"
	inputSearch.Filters.SortSafelist = []string{"stok", "nama", "-stok", "-nama"}

	if paymentSuccess {
		produkList, _, err := app.models.Produk.GetAll(inputSearch.Nama, inputSearch.Filters)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		// Kumpulkan ID produk
		produkIDs := make([]int64, 0, len(produkList))

		for _, produk := range produkList {
			produkIDs = append(produkIDs, produk.ID)
		}

		// Ambil seluruh gambar sekaligus
		gambarMap, err := app.models.Gambar.GetAllByProdukIDs(produkIDs)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		pesanan, err := app.models.Pesanan.GetPesananByIDOnly(pembayaran.PesananID)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		pesanan.TotalAmountFormatted = formatRupiah(decimal.NewFromFloat(pesanan.TotalAmount))

		for j := range pesanan.StatusTimeline {
			pesanan.StatusTimeline[j].CreatedAtFormatted =
				pesanan.StatusTimeline[j].CreatedAt.Format("02/01/2006 - 15:04")
		}

		for j := range pesanan.PesananProduk {
			pesanan.QtyItems += pesanan.PesananProduk[j].Produk.Qty

			// Masukkan gambar ke setiap produk
			pesanan.PesananProduk[j].Produk.Gambar = buildProdukGambar(
				gambarMap[pesanan.PesananProduk[j].Produk.ID],
			)
		}

		countPesanan, err := app.models.Pesanan.CountPesanan()
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		htmlCard, err := app.renderToString("pesanan-card", pesanan)
		if err != nil {
			app.logger.Error("gagal render pesanan card", "error", err)
			return
		}

		message, marshalErr := json.Marshal(map[string]any{
			"type":          "new_order",
			"html":          htmlCard,
			"count_pesanan": countPesanan,
			"pesanan_id":    pesanan.ID,
		})

		if marshalErr == nil {
			app.hub.Publish(message)
		} else {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	// fmt.Printf("%+v\n", pembayaran)

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte("ok"))
}

func (app *application) showPesananHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	// Ambil pesanan
	var total decimal.Decimal
	var totalQty uint16
	produkQty := make(map[int64]uint16)
	produkCatatan := make(map[int64]string)

	cookie, err := r.Cookie("transaction_id")
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if cookie.Value == "" {
		app.badRequestResponse(w, r, errors.New("transaction_id cookie is empty"))
		return
	}
	token := cookie.Value
	idTransaksi := strconv.Itoa(nomorMeja) + "-" + token
	// fmt.Println("lwt")
	pesanan, err := app.models.Pesanan.GetPesananByID(id, idTransaksi)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// fmt.Println("lwr")
	if pesanan.Status == "pending_payment" {
		app.badRequestResponse(w, r, errors.New("transaction  pending on payment"))
		return
	}

	for j := range pesanan.StatusTimeline {
		pesanan.StatusTimeline[j].CreatedAtFormatted = formatTanggalIndonesia(pesanan.StatusTimeline[j].CreatedAt)
	}
	pesanan.TotalAmountFormatted = formatRupiah(decimal.NewFromFloat(pesanan.TotalAmount))

	if isFetch(r) {
		// viewData := map[string]any{
		// 	"Pesanan": pesanan,
		// }

		htmlList, err := app.renderToString("pesanan-status", pesanan)
		if err != nil {
			app.logger.Error("gagal render pesanan status", "error", err)
			app.serverErrorResponse(w, r, err)
			return
		}

		response, err := json.Marshal(map[string]any{
			"html":   htmlList,
			"status": pesanan.Status,
		})
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)

		_, err = w.Write(response)
		if err != nil {
			app.logger.Error("gagal mengirim response JSON", "error", err)
		}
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
	input.Filters.PageSize = app.readInt(qs, "page_size", 100, v)

	input.Filters.Sort = app.readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "nama", "-id", "-nama"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	produkList, _, err := app.models.Produk.GetAllByGroup(input.Nama, input.Filters, true)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// fmt.Printf("Panjang ProdukList: %d", len(produkList))

	// Kumpulkan ID produk
	produkIDs := make([]int64, 0, len(produkList))

	for _, produk := range produkList {
		produkIDs = append(produkIDs, produk.ID)
	}

	// Ambil seluruh gambar sekaligus
	gambarMap, err := app.models.Gambar.GetAllByProdukIDs(produkIDs)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Masukkan gambar ke setiap produk
	for i := range produkList {
		produkList[i].Gambar = buildProdukGambar(
			gambarMap[produkList[i].ID],
		)
	}

	pesananProduk, err := app.models.Pesanan.GetPesananProdukByPesananID(pesanan.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	if pesananProduk == nil || len(*pesananProduk) == 0 {
		app.badRequestResponse(w, r, errors.New("keranjang masih kosong"))
		return
	}
	for i := range *pesananProduk {
		item := &(*pesananProduk)[i]
		total = total.Add(item.Subtotal)
		totalQty += item.Produk.Qty
		produkQty[item.Produk.ID] = item.Produk.Qty
		produkCatatan[item.Produk.ID] = item.Produk.Catatan
		for _, produk := range produkList {
			if item.Produk.ID == produk.ID {
				item.Produk.Gambar = produk.Gambar
				break
			}
		}
	}

	viewData := map[string]any{
		"Pesanan":       pesanan,
		"NomorMeja":     nomorMeja,
		"PesananProduk": pesananProduk,
		"Total":         formatRupiah(total),
		"TotalQty":      totalQty,
		"CSRFToken":     nosurf.Token(r),
	}

	result, err := json.MarshalIndent(pesanan, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))

	templateName := "pesanan"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) customerUpdatePesananHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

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

	token := cookie.Value
	idTransaksi := strconv.Itoa(nomorMeja) + "-" + token
	pesanan, err := app.models.Pesanan.GetPesananByIDAndTransaksiIDPending(id, idTransaksi)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	fmt.Println("disni")
	if pesanan.Status != "pending_payment" {
		app.badRequestResponse(w, r, errors.New("transaction not on pending payment"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	tx, txErr := app.models.DB.BeginTx(ctx, nil)
	if txErr != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	err = app.models.Pesanan.UpdateStatusTx(ctx, tx, pesanan.ID, "cancelled")
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.models.Pesanan.InsertStatusTimelineTX(ctx, tx, pesanan.ID, "cancelled", "customer")
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.models.ReservasiStok.UpdateStatusTx(ctx, tx, pesanan.ID, "released")
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	redirectRoute := r.Header.Get("Redirect-Route")

	if redirectRoute != "" {
		http.Redirect(w, r, redirectRoute, http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)

}

func (app *application) listPesananHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	// Ambil pesanan

	cookie, err := r.Cookie("transaction_id")
	if err != nil || cookie.Value == "" {
		viewData := map[string]any{
			"Pesanan":   nil,
			"NomorMeja": nomorMeja,
			"CSRFToken": nosurf.Token(r),
		}

		templateName := "pesanan-list"

		err = app.render(w, r, http.StatusOK, templateName, viewData)

		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		return
	}

	token := cookie.Value
	idTransaksi := strconv.Itoa(nomorMeja) + "-" + token
	pesanan, err := app.models.Pesanan.ListPesananByIDTransaksi(idTransaksi, "pending_payment")
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	for i := range *pesanan {
		amount := decimal.NewFromFloat((*pesanan)[i].TotalAmount)
		(*pesanan)[i].TotalAmountFormatted = formatRupiah(amount)
		(*pesanan)[i].CreatedAtFormatted = formatTanggal((*pesanan)[i].CreatedAt)
	}

	viewData := map[string]any{
		"Pesanan":   pesanan,
		"NomorMeja": nomorMeja,
		"CSRFToken": nosurf.Token(r),
	}

	templateName := "pesanan-list"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}
