package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/justinas/nosurf"

	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

// func (app *application) showProdukHandler(w http.ResponseWriter, r *http.Request) {
// 	id, err := app.readIDParam(r)
// 	if err != nil {
// 		app.notFoundResponse(w, r)
// 		return
// 	}

// 	produk, err := app.models.Produk.Get(id)
// 	if err != nil {
// 		switch {
// 		case errors.Is(err, data.ErrRecordNotFound):
// 			app.notFoundResponse(w, r)
// 		default:
// 			app.serverErrorResponse(w, r, err)
// 		}
// 		return
// 	}

// 	// Encode the struct to JSON and send it as the HTTP response.
// 	err = app.writeJSON(w, http.StatusOK, envelope{"produk": produk}, nil)
// 	if err != nil {
// 		app.serverErrorResponse(w, r, err)
// 	}

// }

func (app *application) showProdukHandler(w http.ResponseWriter, r *http.Request) {
	slug, err := app.readStringParam(r, "slug")
	if err != nil {
		app.notFoundResponse(w, r)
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

	produk, err := app.models.Produk.Get(slug)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	gambar, err := app.models.Gambar.GetAllByProdukID(produk.ID)

	// Inisialisasi 5 slot gambar
	produk.Gambar = make([]data.ProdukGambar, 5)

	for i := range produk.Gambar {
		produk.Gambar[i].Urutan = int16(i + 1)
	}

	// Isi gambar yang tersedia dari database
	for _, g := range gambar {
		if g.Urutan < 1 || g.Urutan > 5 {
			continue
		}

		produk.Gambar[g.Urutan-1].FilePath = g.FilePath
	} // Inisialisasi 5 slot gambar
	produk.Gambar = make([]data.ProdukGambar, 5)
	produk.HargaFormatted = formatRupiah(
		decimal.NewFromInt(int64(produk.Harga)),
	)

	for i := range produk.Gambar {
		produk.Gambar[i].Urutan = int16(i + 1)
	}

	// Isi gambar yang tersedia dari database
	for _, g := range gambar {
		if g.Urutan < 1 || g.Urutan > 5 {
			continue
		}

		produk.Gambar[g.Urutan-1].FilePath = g.FilePath
	}

	produkList, err := app.models.Produk.GetAllIDAndName(produk.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	type listNamaToCheck struct {
		ID        int64  `json:"id"`
		Nama      string `json:"nama"`
		IsRelated bool   `json:"is_related"`
	}

	// Buat map dari ID produk terkait
	relatedMap := make(map[int64]struct{}, len(produk.ProdukTerkaitIDs))

	for _, id := range produk.ProdukTerkaitIDs {
		relatedMap[id] = struct{}{}
	}

	// Buat hasil response
	listToCheck := make([]listNamaToCheck, 0, len(produkList))

	for _, item := range produkList {
		_, isRelated := relatedMap[item.ID]

		listToCheck = append(listToCheck, listNamaToCheck{
			ID:        item.ID,
			Nama:      item.Nama,
			IsRelated: isRelated,
		})
	}

	viewData := map[string]any{
		"ProdukList": listToCheck,
		"Produk":     produk,
		"CSRFToken":  nosurf.Token(r),
		"GrupProduk": grupProduk,
	}

	result, err := json.MarshalIndent(listToCheck, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))

	err = app.render(w, r, http.StatusOK, "single-produk", viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) createProdukHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var produk data.Produk

	produk.Nama = r.FormValue("nama")
	produk.Deskripsi = r.FormValue("deskripsi")

	if value := r.FormValue("grup_id"); value != "" {
		produk.GrupID, err = strconv.ParseInt(value, 10, 64)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
	}

	if value := r.FormValue("harga_awal"); value != "" {
		HargaAwal, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		produk.HargaAwal = uint32(HargaAwal)
	}

	if value := r.FormValue("diskon"); value != "" {
		diskon, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		produk.Diskon = uint32(diskon)
	}

	harga := uint64(produk.HargaAwal) * uint64(100-produk.Diskon)
	produk.Harga = uint32((harga + 50) / 100)

	if value := r.FormValue("estimasi_waktu_pembuatan"); value != "" {
		estimasi, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		produk.EstimasiWaktuPembuatan = uint32(estimasi)
	}

	if value := r.FormValue("stok"); value != "" {
		stok, err := strconv.ParseUint(value, 10, 16)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}

		produk.Stok = uint16(stok)
	}

	produk.Slug = app.generateSlug(produk.Nama)

	v := validator.New()

	if data.ValidateProduk(v, &produk); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Produk.Insert(&produk)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Redirect atau render response.
	http.Redirect(w, r, "/admin/produk", http.StatusSeeOther)
}

func (app *application) updateProdukHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	produk, err := app.models.Produk.GetById(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var input struct {
		Nama                   string  `form:"nama"`
		Deskripsi              string  `form:"deskripsi"`
		GrupID                 int64   `form:"grup_id"`
		HargaAwal              uint32  `form:"harga_awal"`
		Stok                   uint16  `form:"stok"`
		Diskon                 uint32  `form:"diskon"`
		EstimasiWaktuPembuatan uint32  `form:"estimasi_waktu_pembuatan"`
		MaksimalOrderProduk    int16   `form:"maksimal_order"`
		ProdukTerkait          []int64 `form:"produk_terkait"`
	}

	input.Nama = r.FormValue("nama")
	input.Deskripsi = r.FormValue("deskripsi")

	if value := r.FormValue("grup_id"); value != "" {
		input.GrupID, err = strconv.ParseInt(value, 10, 64)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
	}

	if value := r.FormValue("harga_awal"); value != "" {
		HargaAwal, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		input.HargaAwal = uint32(HargaAwal)
	}

	if value := r.FormValue("diskon"); value != "" {
		diskon, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		input.Diskon = uint32(diskon)
	}

	if value := r.FormValue("estimasi_waktu_pembuatan"); value != "" {
		estimasi, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		input.EstimasiWaktuPembuatan = uint32(estimasi)
	}

	if value := r.FormValue("stok"); value != "" {
		stok, err := strconv.ParseUint(value, 10, 16)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		input.Stok = uint16(stok)
	}

	if value := r.FormValue("maksimal_order"); value != "" {
		maksimalOrder, err := strconv.ParseInt(value, 10, 16)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}
		input.MaksimalOrderProduk = int16(maksimalOrder)
	}

	// Produk terkait
	for _, value := range r.PostForm["produk_terkait"] {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}

		input.ProdukTerkait = append(input.ProdukTerkait, id)
	}

	produk.Nama = input.Nama
	produk.Slug = app.generateSlug(input.Nama)
	produk.Deskripsi = input.Deskripsi
	produk.GrupID = input.GrupID
	produk.HargaAwal = input.HargaAwal
	harga := uint64(input.HargaAwal) * uint64(100-input.Diskon)
	produk.Harga = uint32((harga + 50) / 100)
	produk.EstimasiWaktuPembuatan = input.EstimasiWaktuPembuatan
	produk.Stok = input.Stok
	produk.MaksimalOrderProduk = input.MaksimalOrderProduk
	produk.Diskon = input.Diskon
	produk.ProdukTerkaitIDs = input.ProdukTerkait

	v := validator.New()

	exists, err := app.models.Produk.ExistsByNama(input.Nama, produk.ID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	v.Check(!exists, "nama", "nama produk sudah digunakan")

	data.ValidateProduk(v, produk)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.Produk.Update(produk)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.editConflictResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	http.Redirect(
		w,
		r,
		fmt.Sprintf("/admin/produk/%s", produk.Slug),
		http.StatusSeeOther,
	)
}

func (app *application) deleteProdukHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = app.models.Produk.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}
	// Return a 200 OK status code along with a success message.
	err = app.writeJSON(w, http.StatusOK, envelope{"message": "produk successfully deleted"}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) listProdukHandler(w http.ResponseWriter, r *http.Request) {
	nomorMeja, err := app.readNomorMeja(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	var input struct {
		Nama    string
		IsGroup bool
		data.Filters
	}

	v := validator.New()

	cookieFilter, err := r.Cookie("list_filter")

	if err == nil && cookieFilter.Value != "" {
		values, err := url.ParseQuery(cookieFilter.Value)
		if err == nil {
			sort := values.Get("sort")
			isGroup, _ := strconv.ParseBool(values.Get("is_group"))
			nama := values.Get("nama")

			input.Nama = nama
			input.IsGroup = isGroup
			input.Filters.Sort = sort
		}
	} else {
		input.Nama = ""
		input.IsGroup = true
		input.Sort = "-diskon"
	}

	fmt.Println("Nama", input.Nama, "IsGroup", input.IsGroup, "Sort", input.Sort)

	qs := r.URL.Query()

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 100, v)

	input.Filters.SortSafelist = []string{"-diskon", "harga", "-terjual", "-created_at"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	produkList, metadata, err := app.models.Produk.GetAllByGroup(input.Nama, input.Filters, input.IsGroup)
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

	// Ambil pesanan
	var pesananProduk *[]data.PesananProduk
	var total decimal.Decimal
	var totalQty uint16
	produkQty := make(map[int64]uint16)
	produkCatatan := make(map[int64]string)

	reserved := false
	var expires time.Time

	cookie, err := r.Cookie("transaction_id")
	if err == nil && cookie.Value != "" {
		pesananID, pesananProduk, err := app.models.Pesanan.GetPesananProdukByIDTransaksiPending(strconv.Itoa(nomorMeja)+"-"+cookie.Value, nomorMeja)
		if err != nil {
			if errors.Is(err, data.ErrRecordNotFound) {
				pesananProduk = &[]data.PesananProduk{}
			} else {
				app.serverErrorResponse(w, r, err)
				return
			}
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
			for i := range item.ProdukTerkait {
				produkTerkait := &item.ProdukTerkait[i]
				for _, produk := range produkList {
					if produkTerkait.ID == produk.ID {
						produkTerkait.Gambar = produk.Gambar
						break
					}
				}
			}
		}
		// 2. Periksa reservasi aktif dalam transaksi yang sama.
		reservasi, err := app.models.ReservasiStok.GetReservasiStokActive(pesananID)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		if len(reservasi) != 0 {
			reserved = true
			expires = reservasi[0].ExpiresAt
		}
	} else {
		pesananProduk = &[]data.PesananProduk{}
	}

	groups := make([]data.ProdukGroup, 0)

	groupIndex := make(map[int64]int)

	for _, produk := range produkList {
		index, exists := groupIndex[produk.GrupID]
		produk.Qty = produkQty[produk.ID]
		produk.Catatan = produkCatatan[produk.ID]
		produk.HargaFormatted = formatHarga(produk.Harga)
		produk.HargaAwalFormatted = formatRupiah(decimal.NewFromInt(int64(produk.HargaAwal)))
		produk.TerjualFormatted = formatTerjual(int64(produk.Terjual))

		if !exists {
			index = len(groups)

			groupIndex[produk.GrupID] = index

			groups = append(groups, data.ProdukGroup{
				GrupID:   produk.GrupID,
				GrupNama: produk.GrupNama,
				Produk:   make([]*data.Produk, 0),
			})
		}

		groups[index].Produk = append(groups[index].Produk, produk)
	}

	viewData := map[string]any{
		"Groups":        groups,
		"ProdukList":    produkList,
		"Metadata":      metadata,
		"NomorMeja":     nomorMeja,
		"PesananProduk": pesananProduk,
		"Total":         formatRupiah(total),
		"TotalQty":      totalQty,
		"CSRFToken":     nosurf.Token(r),
		"Reserved":      reserved,
		"Expires":       expires,
		"IsGroup":       input.IsGroup,
		"Nama":          input.Nama,
		"Sort":          input.Filters.Sort,
	}

	// fmt.Println(reserved)

	// result, err := json.MarshalIndent(groups, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(string(result))

	templateName := "produk"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

func (app *application) listProdukHandlerFetch(w http.ResponseWriter, r *http.Request) {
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
		Nama    string
		IsGroup bool
		data.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Nama = app.readString(qs, "nama", "")

	input.IsGroup = app.readBool(qs, "is_group", true)

	input.Filters.Page = app.readInt(qs, "page", 1, v)
	input.Filters.PageSize = app.readInt(qs, "page_size", 100, v)

	input.Filters.Sort = app.readString(qs, "sort", "-diskon")
	input.Filters.SortSafelist = []string{"-diskon", "harga", "-terjual", "-created_at"}

	if data.ValidateFilters(v, input.Filters); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	// app.logger.Info("Query parameter",
	// 	"sort", input.Filters.Sort,
	// 	"is_group", input.IsGroup,
	// 	"nama", input.Nama,
	// )

	values := url.Values{}

	values.Set("sort", input.Filters.Sort)
	values.Set("is_group", strconv.FormatBool(input.IsGroup))
	values.Set("nama", input.Nama)

	cookieFilter := &http.Cookie{
		Name:     "list_filter",
		Value:    values.Encode(),
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookieFilter)

	produkList, _, err := app.models.Produk.GetAllByGroup(input.Nama, input.Filters, input.IsGroup)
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

	// Ambil pesanan
	// var pesananProduk *[]data.PesananProduk
	var total decimal.Decimal
	var totalQty uint16
	produkQty := make(map[int64]uint16)
	produkCatatan := make(map[int64]string)

	// reserved := false
	// var expires time.Time

	cookie, err := r.Cookie("transaction_id")
	if err == nil && cookie.Value != "" {
		_, pesananProduk, err := app.models.Pesanan.GetPesananProdukByIDTransaksiPending(strconv.Itoa(nomorMeja)+"-"+cookie.Value, nomorMeja)
		if err != nil {
			if errors.Is(err, data.ErrRecordNotFound) {
				pesananProduk = &[]data.PesananProduk{}
			} else {
				app.serverErrorResponse(w, r, err)
				return
			}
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
			for i := range item.ProdukTerkait {
				produkTerkait := &item.ProdukTerkait[i]
				for _, produk := range produkList {
					if produkTerkait.ID == produk.ID {
						produkTerkait.Gambar = produk.Gambar
						break
					}
				}
			}
		}
		// 2. Periksa reservasi aktif dalam transaksi yang sama.
		// reservasi, err := app.models.ReservasiStok.GetReservasiStokActive(pesananID)
		// if err != nil {
		// 	app.serverErrorResponse(w, r, err)
		// 	return
		// }

		// if len(reservasi) != 0 {
		// 	reserved = true
		// 	expires = reservasi[0].ExpiresAt
		// }
	} else {
		// pesananProduk = &[]data.PesananProduk{}
	}

	groups := make([]data.ProdukGroup, 0)

	groupIndex := make(map[int64]int)

	for _, produk := range produkList {
		index, exists := groupIndex[produk.GrupID]
		produk.Qty = produkQty[produk.ID]
		produk.Catatan = produkCatatan[produk.ID]
		produk.HargaFormatted = formatHarga(produk.Harga)
		produk.HargaAwalFormatted = formatRupiah(decimal.NewFromInt(int64(produk.HargaAwal)))
		produk.TerjualFormatted = formatTerjual(int64(produk.Terjual))

		if !exists {
			index = len(groups)

			groupIndex[produk.GrupID] = index

			groups = append(groups, data.ProdukGroup{
				GrupID:   produk.GrupID,
				GrupNama: produk.GrupNama,
				Produk:   make([]*data.Produk, 0),
			})
		}

		groups[index].Produk = append(groups[index].Produk, produk)
	}

	viewData := map[string]any{
		"Groups":     groups,
		"ProdukList": produkList,
		"IsGroup":    input.IsGroup,
		// "Metadata":      metadata,
		// "NomorMeja":     nomorMeja,
		// "PesananProduk": pesananProduk,
		// "Total":         formatRupiah(total),
		// "TotalQty":      totalQty,
		// "CSRFToken":     nosurf.Token(r),
		// "Reserved":      reserved,
		// "Expires":       expires,
	}

	// fmt.Println(reserved)

	// _, err = json.MarshalIndent(viewData, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(input.IsGroup)

	// result, err := json.MarshalIndent(produkList, "", "  ")
	// if err != nil {
	// 	log.Println(err)
	// 	return
	// }

	// fmt.Println(string(result))

	htmlList, err := app.renderToString("produk-list", viewData)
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

	// templateName := "produk"

	// err = app.render(w, r, http.StatusOK, templateName, viewData)
	// if err != nil {
	// 	app.serverErrorResponse(w, r, err)
	// 	return
	// }
}

func (app *application) updateGambarProdukHandler(w http.ResponseWriter, r *http.Request) {
	idProduk, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	urutan, err := app.readInt16Param(r, "urutan")
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	if urutan < 1 || urutan > 5 {
		app.badRequestResponse(w, r, errors.New("urutan must be between 1 and 5"))
		return
	}

	produk, err := app.models.Produk.GetById(idProduk)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	//upload gambar
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)

	file, header, err := r.FormFile("gambar")
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	defer file.Close()

	// Validasi ukuran
	if header.Size > 5<<20 {
		app.badRequestResponse(w, r, errors.New("image exceeds 5 MB"))
		return
	}

	contentType, err := validateImage(file, header)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	filename := uuid.New().String()

	fmt.Println("Produk Id:", idProduk)
	fmt.Println("UU Id:", filename)
	fmt.Println("Content Type:", contentType)

	oldPath, err := app.models.Gambar.GetByProdukIDAndUrutan(idProduk, urutan)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		app.serverErrorResponse(w, r, err)
		return
	}

	fmt.Println("Old path:", oldPath)

	if oldPath != "" {
		err := os.Remove(filepath.Join("internal/static/uploads", oldPath))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			app.logger.Error("failed to delete old image", "error", err)
		}
	}

	// Ambil dimensi gambar
	img, format, err := image.DecodeConfig(file)
	if err != nil {
		fmt.Println("Decode error:", err)
		app.badRequestResponse(w, r, errors.New("invalid image file"))
		return
	}

	fmt.Println("Format:", format)
	fmt.Println("Width:", img.Width)
	fmt.Println("Height:", img.Height)

	if img.Width > math.MaxInt16 || img.Height > math.MaxInt16 {
		app.badRequestResponse(w, r, errors.New("image dimensions are too large"))
		return
	}

	width := int16(img.Width)
	height := int16(img.Height)

	fmt.Println("width:", width)

	// Kembalikan posisi file ke awal
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// 6. Simpan gambar baru ke local storage
	ext := filepath.Ext(header.Filename)
	newPath := filepath.Join("produk", filename+ext)

	fullPath := filepath.Join("internal/static/uploads", newPath)

	err = os.MkdirAll(filepath.Dir(fullPath), 0755)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	// Simpan file baru
	dst, err := os.Create(fullPath)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	_, copyErr := io.Copy(dst, file)
	closeErr := dst.Close()

	if copyErr != nil {
		os.Remove(fullPath)
		app.serverErrorResponse(w, r, copyErr)
		return
	}

	if closeErr != nil {
		os.Remove(fullPath)
		app.serverErrorResponse(w, r, closeErr)
		return
	}

	// 7. UPSERT data gambar ke PostgreSQL
	gambar := &data.Gambar{
		ProdukID: idProduk,
		FilePath: newPath,
		Width: sql.NullInt16{
			Int16: width,
			Valid: true,
		},
		Height: sql.NullInt16{
			Int16: height,
			Valid: true,
		},
		Urutan:      urutan,
		IsThumbnail: urutan == 1,
	}

	err = app.models.Gambar.Upsert(gambar)
	if err != nil {
		os.Remove(fullPath) // Bersihkan file baru jika database gagal
		app.serverErrorResponse(w, r, err)
		return
	}

	// 8. Hapus gambar lama setelah UPSERT berhasil
	if oldPath != "" && oldPath != newPath {
		err := os.Remove(filepath.Join("internal/static/uploads", oldPath))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			app.logger.Error("failed to delete old image", "error", err)
		}
	}

	http.Redirect(w, r, fmt.Sprintf("/admin/produk/%s", produk.Slug), http.StatusSeeOther)

}

func (app *application) showCartHandler(w http.ResponseWriter, r *http.Request) {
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

	// Ambil pesanan
	var pesananProduk *[]data.PesananProduk
	var pesananID int64
	var total decimal.Decimal
	var totalQty uint16
	produkQty := make(map[int64]uint16)
	produkCatatan := make(map[int64]string)

	cookie, err := r.Cookie("transaction_id")
	if err == nil && cookie.Value != "" {
		pesananID, pesananProduk, err = app.models.Pesanan.GetPesananProdukByIDTransaksiPending(strconv.Itoa(nomorMeja)+"-"+cookie.Value, nomorMeja)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		if pesananProduk == nil || len(*pesananProduk) == 0 {
			app.badRequestResponse(w, r, errors.New("keranjang masih kosong"))
			return
		}
		reservasi, err := app.models.ReservasiStok.GetReservasiStokActive(pesananID)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}

		if len(reservasi) != 0 {
			http.Redirect(w, r, fmt.Sprintf("/meja/%d", nomorMeja), http.StatusSeeOther)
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
			for i := range item.ProdukTerkait {
				produkTerkait := &item.ProdukTerkait[i]
				// fmt.Println(produkTerkait.Nama)
				for _, produk := range produkList {
					// fmt.Printf("%d", produkTerkait.ID)
					// fmt.Printf("%d", produk.ID)
					if produkTerkait.ID == produk.ID {
						produkTerkait.Gambar = produk.Gambar
						break
					}
				}
				// fmt.Printf("Gambar: %+v\n", produkTerkait.Gambar)
			}
		}
	} else {
		pesananProduk = &[]data.PesananProduk{}
		app.badRequestResponse(w, r, err)
		return
	}

	viewData := map[string]any{
		"NomorMeja":     nomorMeja,
		"PesananProduk": pesananProduk,
		"Total":         formatRupiah(total),
		"TotalQty":      totalQty,
		"CSRFToken":     nosurf.Token(r),
	}

	result, err := json.MarshalIndent(pesananProduk, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))

	templateName := "cart"

	err = app.render(w, r, http.StatusOK, templateName, viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}
