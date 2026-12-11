package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/justinas/nosurf"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

func (app *application) createGrupProdukHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Nama string `json:"nama"`
	}
	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	grupProduk := &data.GrupProduk{
		Nama: input.Nama,
	}

	// Initialize a new Validator instance.
	v := validator.New()

	if data.ValidateGrupProduk(v, grupProduk); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.GrupProduk.Insert(grupProduk)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/grupproduk/%d", grupProduk.ID))

	err = app.writeJSON(w, http.StatusCreated, envelope{"grup_produk": grupProduk}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

func (app *application) createGrupProdukHandlerNew(w http.ResponseWriter, r *http.Request) {

	err := r.ParseForm()
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var grup data.GrupProduk

	grup.Nama = r.FormValue("nama")

	if value := r.FormValue("urutan"); value != "" {
		urutan, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}

		grup.Urutan = int32(urutan)
	}

	// Initialize a new Validator instance.
	v := validator.New()

	if data.ValidateGrupProduk(v, &grup); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	// fmt.Println(grup.Urutan)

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

	if grup.Urutan > int32(len(grupProduk)+1) {
		v.AddError("urutan", "must not exceed the next available position")
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.GrupProduk.Insert(&grup)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/grup-produk", http.StatusSeeOther)
}

func (app *application) showGrupProdukHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	grupProdukList, err := app.models.Produk.GetAllGrupProduk()
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	grupProduk, err := app.models.GrupProduk.GetById(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	jumlahGrup := len(grupProdukList)

	jumlahOptions := make([]int, jumlahGrup)
	for i := range jumlahOptions {
		jumlahOptions[i] = i + 1
	}

	viewData := map[string]any{
		"JumlahOptions": jumlahOptions,
		"GrupProduk":    grupProduk,
		"CSRFToken":     nosurf.Token(r),
	}

	result, err := json.MarshalIndent(viewData, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(string(result))

	err = app.render(w, r, http.StatusOK, "single-grup-produk", viewData)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) updateGrupProdukHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	_, err = app.models.GrupProduk.GetById(id)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	var grup data.GrupProduk

	grup.ID = id
	grup.Nama = r.FormValue("nama")

	if value := r.FormValue("urutan"); value != "" {
		urutan, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			app.badRequestResponse(w, r, err)
			return
		}

		grup.Urutan = int32(urutan)
	}

	// Initialize a new Validator instance.
	v := validator.New()

	if data.ValidateGrupProduk(v, &grup); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	// fmt.Println(grup.Urutan)

	grupProdukList, err := app.models.Produk.GetAllGrupProduk()
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	if grup.Urutan > int32(len(grupProdukList)) {
		v.AddError("urutan", "must not exceed the next available position")
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.models.GrupProduk.Update(&grup)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFoundResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	http.Redirect(w, r, "/admin/grup-produk", http.StatusSeeOther)
}
