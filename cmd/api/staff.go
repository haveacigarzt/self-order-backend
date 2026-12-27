package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/justinas/nosurf"
	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

func (app *application) staffMainHandler(w http.ResponseWriter, r *http.Request) {
	status := "paid"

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
			pesanan[i].StatusTimeline[j].CreatedAtFormatted = formatTanggalIndonesia(pesanan[i].StatusTimeline[j].CreatedAt)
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

	countPesanan, err := app.models.Pesanan.CountPesanan()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	viewData := map[string]any{
		"Pesanan":      pesanan,
		"CSRFToken":    nosurf.Token(r),
		"Status":       status,
		"CountPesanan": countPesanan,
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

func (app *application) staffStokHandler(w http.ResponseWriter, r *http.Request) {
	grupProduk, err := app.models.Produk.GetAllGrupProduk()
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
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

	input.Filters.GrupID = app.readInt(qs, "filter", 0, v)

	input.Filters.Sort = app.readString(qs, "sort", "stok")
	input.Filters.SortSafelist = []string{"stok", "nama", "-stok", "-nama"}

	if data.ValidateProdukFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	app.logger.Info("Query parameter",
		"sort", input.Filters.Sort,
		"filter", input.Filters.GrupID,
		"nama", input.Nama,
	)

	produkList, _, err := app.models.Produk.GetAll(input.Nama, input.Filters)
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

	// Masukkan gambar ke setiap produk
	for i := range produkList {
		produkList[i].Gambar = buildProdukGambar(
			gambarMap[produkList[i].ID],
		)
	}

	viewData := map[string]any{
		"Produk":     produkList,
		"GrupProduk": grupProduk,
		"CSRFToken":  nosurf.Token(r),
		"Sort":       input.Sort,
		"GrupID":     input.Filters.GrupID,
	}

	if isFetch(r) {
		htmlList, err := app.renderToString("produk-list-staff", viewData)
		if err != nil {
			app.logger.Error("gagal render produk list", "error", err)
			app.serverErrorResponse(w, r, err)
			return
		}

		response, err := json.Marshal(map[string]any{
			"html": htmlList,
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

	templateName := "staff-stok"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) staffUpdateStokHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

	var input data.ProdukStokUpdate

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		log.Printf("JSON Decode Error: %T: %v", err, err)
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	data.ValidateProdukStokUpdate(v, input.Stok)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	produk, err := app.models.Produk.GetById(id)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Produk.UpdateStok(produk.ID, input.Stok, produk.Version)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	grupProduk, err := app.models.Produk.GetAllGrupProduk()
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	var inputSearch struct {
		Nama string
		data.Filters
	}

	inputSearch.Nama = ""
	inputSearch.Filters.GrupID = 1
	inputSearch.Filters.Sort = "-stok"
	inputSearch.Filters.SortSafelist = []string{"stok", "nama", "-stok", "-nama"}

	if data.ValidateFilters(v, inputSearch.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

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

	// Masukkan gambar ke setiap produk
	for i := range produkList {
		produkList[i].Gambar = buildProdukGambar(
			gambarMap[produkList[i].ID],
		)
	}

	viewData := map[string]any{
		"Produk":     produkList,
		"GrupProduk": grupProduk,
		"CSRFToken":  nosurf.Token(r),
	}

	htmlList, err := app.renderToString("produk-list-staff", viewData)
	if err != nil {
		app.logger.Error("gagal render produk list", "error", err)
		app.serverErrorResponse(w, r, err)
		return
	}

	response, err := json.Marshal(map[string]any{
		"html":        htmlList,
		"produk_nama": produk.Nama,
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

	// result, err := json.MarshalIndent(viewData, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(string(result))

	// templateName := "staff-stok"

	// err = app.render(w, r, http.StatusOK, templateName, viewData)
	// if err != nil {
	// 	app.serverErrorResponse(w, r, err)
	// 	return
	// }
}

func (app *application) staffMainFetchHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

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
			pesanan[i].StatusTimeline[j].CreatedAtFormatted = formatTanggalIndonesia(pesanan[i].StatusTimeline[j].CreatedAt)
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

	countPesanan, err := app.models.Pesanan.CountPesanan()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// viewData := map[string]any{
	// 	"Pesanan":      pesanan,
	// 	"Status":       status,
	// 	"CountPesanan": countPesanan,
	// }

	viewData := map[string]any{
		"Pesanan":      pesanan,
		"Status":       status,
		"CountPesanan": countPesanan,
	}

	htmlList, err := app.renderToString("pesanan-card-list", viewData)
	if err != nil {
		app.logger.Error("gagal render pesanan card list", "error", err)
		app.serverErrorResponse(w, r, err)
		return
	}

	response, err := json.Marshal(map[string]any{
		"html":          htmlList,
		"count_pesanan": countPesanan,
		"status":        status,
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
}

func (app *application) staffUpdateStatusHandler(w http.ResponseWriter, r *http.Request) {
	if !isFetch(r) {
		app.notFoundResponse(w, r)
		return
	}

	status, err := app.readStringParam(r, "status")
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var updaragedStatus string

	switch status {
	case "paid":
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

	// Get Updated PesananList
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
			pesanan[i].StatusTimeline[j].CreatedAtFormatted = formatTanggalIndonesia(pesanan[i].StatusTimeline[j].CreatedAt)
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

	countPesanan, err := app.models.Pesanan.CountPesanan()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	viewData := map[string]any{
		"Pesanan":      pesanan,
		"Status":       status,
		"CountPesanan": countPesanan,
	}

	htmlList, err := app.renderToString("pesanan-card-list", viewData)
	if err != nil {
		app.logger.Error("gagal render pesanan card list", "error", err)
		app.serverErrorResponse(w, r, err)
		return
	}

	response, err := json.Marshal(map[string]any{
		"html":            htmlList,
		"count_pesanan":   countPesanan,
		"status":          status,
		"upgraded_status": strings.ToUpper(updaragedStatus),
		"pesanan_id":      id,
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
}
