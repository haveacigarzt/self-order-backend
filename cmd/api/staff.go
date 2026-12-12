package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/justinas/nosurf"
	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

func (app *application) staffMainHandler(w http.ResponseWriter, r *http.Request) {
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

	pesanan, err := app.models.Pesanan.ListPesanan()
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
