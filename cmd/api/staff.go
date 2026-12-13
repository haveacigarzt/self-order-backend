package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/justinas/nosurf"
	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

func (app *application) staffMainHandler(w http.ResponseWriter, r *http.Request) {
	status, err := app.readStringParam(r, "status")
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	switch status {
	case "paid", "cooking", "served", "confirmed":
		// Valid
	default:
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
	input.Filters.PageSize = app.readInt(qs, "page_size", 50, v)

	input.Filters.Sort = app.readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "nama", "-id", "-nama"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	produkList, _, err := app.models.Produk.GetAllByGroup(input.Nama, input.Filters)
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

	pesanan, err := app.models.Pesanan.ListPesanan(status)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	for i := range pesanan {
		for j := range pesanan[i].StatusTimeline {
			pesanan[i].StatusTimeline[j].CreatedAtFormatted =
				pesanan[i].StatusTimeline[j].CreatedAt.Format("02/01/2006 - 15:04")
		}
		pesanan[i].TotalAmountFormatted = formatRupiah(decimal.NewFromFloat(pesanan[i].TotalAmount))
		for j := range pesanan[i].PesananProduk {
			pesanan[i].QtyItems += pesanan[i].PesananProduk[j].Produk.Qty

			// Masukkan gambar ke setiap produk
			pesanan[i].PesananProduk[j].Produk.Gambar = buildProdukGambar(
				gambarMap[pesanan[i].PesananProduk[j].Produk.ID],
			)
		}
	}

	viewData := map[string]any{
		"Pesanan":   pesanan,
		"CSRFToken": nosurf.Token(r),
		"Status":    status,
	}

	result, err := json.MarshalIndent(pesanan, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))

	templateName := "staff-main"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) staffUpdateStatusHandler(w http.ResponseWriter, r *http.Request) {
	status, err := app.readStringParam(r, "status")
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var updaragedStatus string

	switch status {
	case "paid":
		// Valid
		updaragedStatus = "cooking"
	case "cooking":
		updaragedStatus = "served"
	case "served":
		updaragedStatus = "confirmed"
	default:
		app.notFoundResponse(w, r)
		return
	}

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	_, err = app.models.Pesanan.GetPesananByIDAndStatus(id, status)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	ctx := r.Context()
	tx, err := app.models.Pesanan.DB.BeginTx(ctx, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	defer tx.Rollback()

	err = app.models.Pesanan.Update(ctx, tx, id, updaragedStatus)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.models.Pesanan.InsertStatusTimelineTX(
		ctx,
		tx,
		id,
		updaragedStatus,
		"kitchen",
	)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := tx.Commit(); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// fmt.Println(updaragedStatus)

	http.Redirect(
		w,
		r,
		fmt.Sprintf("/staff/pesanan/%s", updaragedStatus),
		http.StatusSeeOther,
	)
}
