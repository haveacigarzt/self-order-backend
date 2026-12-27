package main

import (
	"expvar"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.Handler(
		http.MethodGet,
		"/static/*filepath",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("./internal/static")),
		),
	)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)

	router.HandlerFunc(http.MethodPost, "/v1/grupproduk", app.createGrupProdukHandler)

	// router.HandlerFunc(http.MethodPost, "/v1/produk", app.requireActivatedUser(app.createProdukHandler))

	// router.HandlerFunc(http.MethodGet, "/v1/produk/:id", app.requirePermission("produk:read", app.requireActivatedUser(app.showProdukHandler)))

	// router.HandlerFunc(http.MethodPost, "/admin/produk/:id", app.requireActivatedUser(app.updateProdukHandler))

	router.HandlerFunc(http.MethodDelete, "/v1/produk/:id", app.requireActivatedUser(app.deleteProdukHandler))
	// router.HandlerFunc(http.MethodGet, "/v1/produk", app.requireActivatedUser(app.listProdukHandler))

	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja", app.listProdukHandler)
	router.HandlerFunc(http.MethodGet, "/mejafetch/:nomor_meja", app.listProdukHandlerFetch)
	router.HandlerFunc(http.MethodPost, "/meja/:nomor_meja", app.addPesananHandler)
	router.HandlerFunc(http.MethodPatch, "/meja/:nomor_meja/cart/:id", app.reducePesananHandler)
	router.HandlerFunc(http.MethodDelete, "/meja/:nomor_meja/cart/:id", app.removePesananHandler)
	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja/cart", app.showCartHandler)
	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja/pembayaran", app.showPembayaranHandler)
	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja/pembayaranfetch", app.showPembayaranFetchHandler)
	router.HandlerFunc(http.MethodPost, "/meja/:nomor_meja/pembayaran", app.createPembayaranHandler)
	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja/pesanan", app.listPesananHandler)
	router.HandlerFunc(http.MethodGet, "/meja/:nomor_meja/pesanan/:id", app.showPesananHandler)
	router.HandlerFunc(http.MethodPatch, "/meja/:nomor_meja/pesanan/:id", app.customerUpdatePesananHandler)

	// midtrans
	router.HandlerFunc(http.MethodPost, "/webhook/midtrans", app.midtransNotificationHandler)

	// admin
	router.HandlerFunc(http.MethodPost, "/admin/produk", app.createProdukHandler)
	router.HandlerFunc(http.MethodGet, "/admin/produk", app.adminMainHandler)
	router.HandlerFunc(http.MethodGet, "/admin/produk/:slug", app.showProdukHandler)
	router.HandlerFunc(http.MethodPost, "/admin/produk/:id", app.updateProdukHandler)
	router.HandlerFunc(http.MethodPost, "/admin/produk/:id/gambar/:urutan", app.updateGambarProdukHandler)
	router.HandlerFunc(http.MethodGet, "/admin/grup-produk", app.adminGrupProdukHandler)
	router.HandlerFunc(http.MethodPost, "/admin/grup-produk", app.createGrupProdukHandlerNew)
	router.HandlerFunc(http.MethodGet, "/admin/grup-produk/:id", app.showGrupProdukHandler)
	router.HandlerFunc(http.MethodPost, "/admin/grup-produk/:id", app.updateGrupProdukHandler)

	// staff
	router.HandlerFunc(http.MethodGet, "/staff/pesanan", app.staffMainHandler)
	router.HandlerFunc(http.MethodGet, "/staff/pesanan/:status", app.staffMainFetchHandler)
	router.HandlerFunc(http.MethodPatch, "/staff/pesanan/:status/:id", app.staffUpdateStatusHandler)

	router.HandlerFunc(http.MethodGet, "/staff/stok", app.staffStokHandler)
	router.HandlerFunc(http.MethodPatch, "/staff/stok/:id", app.staffUpdateStokHandler)

	// ws
	router.HandlerFunc(http.MethodGet, "/ws/staff", app.hub.ServeWS)

	router.HandlerFunc(http.MethodPost, "/v1/users", app.registerUserHandler)
	router.HandlerFunc(http.MethodPut, "/v1/users/activated", app.activateUserHandler)

	router.HandlerFunc(http.MethodPost, "/v1/tokens/authentication", app.createAuthenticationTokenHandler)

	router.Handler(http.MethodGet, "/debug/vars", expvar.Handler())

	// return app.metrics(app.recoverPanic(app.enableCORS(app.rateLimit(app.csrf(app.authenticate(router))))))
	return app.metrics(app.recoverPanic(app.enableCORS(app.rateLimit(app.csrf(app.authenticate(router))))))
}
