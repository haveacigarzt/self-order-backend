package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unicode"

	"github.com/julienschmidt/httprouter"
	"github.com/shopspring/decimal"
	"selforder.pramana.net/internal/data"
	"selforder.pramana.net/internal/validator"
)

// Define an envelope type.
type envelope map[string]any

func (app *application) readIDParam(r *http.Request) (int64, error) {
	params := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.ParseInt(params.ByName("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}
	return id, nil
}

func (app *application) readNomorMeja(r *http.Request) (int, error) {
	params := httprouter.ParamsFromContext(r.Context())

	nomorMeja, err := strconv.Atoi(params.ByName("nomor_meja"))
	if err != nil || nomorMeja < 1 || nomorMeja > app.config.maxMeja {
		return 0, errors.New("invalid nomor meja")
	}

	return nomorMeja, nil
}

func (app *application) readStringParam(r *http.Request, key string) (string, error) {
	params := httprouter.ParamsFromContext(r.Context())
	param := params.ByName(key)

	if param == "" {
		return "", errors.New("invalid " + key + " parameter")
	}

	return param, nil
}

func (app *application) readIntParam(r *http.Request, key string) (int64, error) {
	params := httprouter.ParamsFromContext(r.Context())
	param := params.ByName(key)

	if param == "" {
		return 0, errors.New("invalid " + key + " parameter")
	}

	value, err := strconv.ParseInt(param, 10, 64)
	if err != nil {
		return 0, errors.New("invalid " + key + " parameter")
	}

	return value, nil
}

func (app *application) readInt16Param(r *http.Request, key string) (int16, error) {
	params := httprouter.ParamsFromContext(r.Context())
	param := params.ByName(key)

	if param == "" {
		return 0, errors.New("invalid " + key + " parameter")
	}

	value, err := strconv.ParseInt(param, 10, 16)
	if err != nil {
		return 0, errors.New("invalid " + key + " parameter")
	}

	return int16(value), nil
}

// Change the data parameter to have the type envelope instead of any.
func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	js = append(js, '\n')
	for key, value := range headers {
		w.Header()[key] = value
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
	return nil
}

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// Use http.MaxBytesReader() to limit the size of the request body to 1MB.
	maxBytes := 1_048_576
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))
	// Initialize the json.Decoder, and call the DisallowUnknownFields() method on it
	// before decoding. This means that if the JSON from the client now includes any
	// field which cannot be mapped to the target destination, the decoder will return
	// an error instead of just ignoring the field.
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	// Decode the request body to the destination.
	err := dec.Decode(dst)
	if err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var invalidUnmarshalError *json.InvalidUnmarshalError
		// Add a new maxBytesError variable.
		var maxBytesError *http.MaxBytesError
		switch {
		case errors.As(err, &syntaxError):
			return fmt.Errorf("body contains badly-formed JSON (at character %d)", syntaxError.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("body contains badly-formed JSON")
		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return fmt.Errorf("body contains incorrect JSON type for field %q", unmarshalTypeError.Field)
			}
			return fmt.Errorf("body contains incorrect JSON type (at character %d)", unmarshalTypeError.Offset)
		case errors.Is(err, io.EOF):
			return errors.New("body must not be empty")
		// If the JSON contains a field which cannot be mapped to the target destination
		// then Decode() will now return an error message in the format "json: unknown
		// field "<name>"". We check for this, extract the field name from the error,
		// and interpolate it into our custom error message. Note that there's an open
		// issue at https://github.com/golang/go/issues/29035 regarding turning this
		// into a distinct error type in the future.
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			fieldName := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return fmt.Errorf("body contains unknown key %s", fieldName)
		// Use the errors.As() function to check whether the error has the type
		// *http.MaxBytesError. If it does, then it means the request body exceeded our
		// size limit of 1MB and we return a clear error message.
		case errors.As(err, &maxBytesError):
			return fmt.Errorf("body must not be larger than %d bytes", maxBytesError.Limit)
		case errors.As(err, &invalidUnmarshalError):
			panic(err)
		default:
			return err
		}
	}
	// Call Decode() again, using a pointer to an empty anonymous struct as the
	// destination. If the request body only contained a single JSON value this will
	// return an io.EOF error. So if we get anything else, we know that there is
	// additional data in the request body and we return our own custom error message.
	err = dec.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return errors.New("body must only contain a single JSON value")
	}
	return nil
}

func (app *application) generateSlug(name string) string {
	// Convert the name to lowercase.
	slug := strings.ToLower(name)
	// Replace spaces with hyphens.
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove any remaining non-alphanumeric characters (except hyphens).
	slug = strings.TrimFunc(slug, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '-'
	})
	return slug
}

// The readString() helper returns a string value from the query string, or the provided
// default value if no matching key could be found.
func (app *application) readString(qs url.Values, key string, defaultValue string) string {
	// Extract the value for a given key from the query string. If no key exists this
	// will return the empty string "".
	s := qs.Get(key)
	// If no key exists (or the value is empty) then return the default value.
	if s == "" {
		return defaultValue
	}
	// Otherwise return the string.
	return s
}

// The readCSV() helper reads a string value from the query string and then splits it
// into a slice on the comma character. If no matching key could be found, it returns
// the provided default value.
// func (app *application) readCSV(qs url.Values, key string, defaultValue []string) []string {
// 	// Extract the value from the query string.
// 	csv := qs.Get(key)
// 	// If no key exists (or the value is empty) then return the default value.
// 	if csv == "" {
// 		return defaultValue
// 	}
// 	// Otherwise parse the value into a []string slice and return it.
// 	return strings.Split(csv, ",")
// }

// The readInt() helper reads a string value from the query string and converts it to an
// integer before returning. If no matching key could be found it returns the provided
// default value. If the value couldn't be converted to an integer, then we record an
// error message in the provided Validator instance.
func (app *application) readInt(qs url.Values, key string, defaultValue int, v *validator.Validator) int {
	// Extract the value from the query string.
	s := qs.Get(key)
	// If no key exists (or the value is empty) then return the default value.
	if s == "" {
		return defaultValue
	}
	// Try to convert the value to an int. If this fails, add an error message to the
	// validator instance and return the default value.
	i, err := strconv.Atoi(s)
	if err != nil {
		v.AddError(key, "must be an integer value")
		return defaultValue
	}
	// Otherwise, return the converted integer value.
	return i
}

func (app *application) readBool(qs url.Values, key string, defaultValue bool) bool {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	b, err := strconv.ParseBool(s)
	if err != nil {
		return defaultValue
	}

	return b
}

func (app *application) background(fn func()) {
	// Increment the WaitGroup counter.
	app.wg.Add(1)
	// Launch the background goroutine.
	go func() {
		// Use defer to decrement the WaitGroup counter before the goroutine returns.
		defer app.wg.Done()
		defer func() {
			if err := recover(); err != nil {
				app.logger.Error(fmt.Sprintf("%v", err))
			}
		}()
		fn()
	}()
}

func (app *application) render(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	page string,
	data any,
) error {
	ts, ok := app.templateCache[page]
	if !ok {
		return fmt.Errorf("template %s tidak ditemukan", page)
	}

	buf := new(bytes.Buffer)

	err := ts.ExecuteTemplate(buf, page, data)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	_, err = buf.WriteTo(w)
	if err != nil {
		return err
	}

	return nil
}

func (app *application) renderToString(page string, data any) (string, error) {
	ts, ok := app.templateCache[page]
	if !ok {
		return "", fmt.Errorf("template %s tidak ditemukan", page)
	}

	buf := new(bytes.Buffer)

	err := ts.ExecuteTemplate(buf, page, data)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func generateRandomString() (string, error) {
	bytes := make([]byte, 32) // 256-bit

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func generateRandomStringShort() (string, error) {
	bytes := make([]byte, 4) // 32-bit

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}

func newTemplateCache() (map[string]*template.Template, error) {
	cache := make(map[string]*template.Template)

	funcMap := template.FuncMap{
		"toJSON": func(v any) string {
			b, err := json.Marshal(v)
			if err != nil {
				return ""
			}

			return base64.StdEncoding.EncodeToString(b)
		},
		"add": func(a, b int) int {
			return a + b
		},
		"dict": func(values ...any) (map[string]any, error) {
			if len(values)%2 != 0 {
				return nil, fmt.Errorf("dict requires an even number of arguments")
			}

			result := make(map[string]any)

			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict keys must be strings")
				}

				result[key] = values[i+1]
			}

			return result, nil
		},
	}

	ts, err := template.New("").Funcs(funcMap).ParseFiles(
		"./internal/views/produk.tmpl",
		"./internal/views/produk-list.tmpl",
		"./internal/views/produk-card.tmpl",
		"./internal/views/back-to-top.tmpl",
		"./internal/views/footer.tmpl",
		"./internal/views/footer-2.tmpl",
		"./internal/views/modal-produk.tmpl",
		"./internal/views/modal-produk-new.tmpl",
		"./internal/views/modal-grup-new.tmpl",
		"./internal/views/error.tmpl",
		"./internal/views/single-produk.tmpl",
		"./internal/views/single-grup-produk.tmpl",
		"./internal/views/admin-main.tmpl",
		"./internal/views/staff-main.tmpl",
		"./internal/views/staff-stok.tmpl",
		"./internal/views/admin-grup-produk.tmpl",
		"./internal/views/produk-list-admin.tmpl",
		"./internal/views/produk-list-staff.tmpl",
		"./internal/views/cart.tmpl",
		"./internal/views/pembayaran.tmpl",
		"./internal/views/pesanan.tmpl",
		"./internal/views/pesanan-card.tmpl",
		"./internal/views/pesanan-card-list.tmpl",
		"./internal/views/pesanan-list.tmpl",
		"./internal/views/pesanan-status.tmpl",
		"./internal/views/toast.tmpl",
	)
	if err != nil {
		return nil, err
	}

	cache["produk"] = ts
	cache["produk-list"] = ts
	cache["produk-card"] = ts
	cache["back-to-top"] = ts
	cache["footer"] = ts
	cache["footer-2"] = ts
	cache["modal-produk"] = ts
	cache["modal-produk-new"] = ts
	cache["modal-grup-new"] = ts
	cache["error"] = ts
	cache["single-produk"] = ts
	cache["single-grup-produk"] = ts
	cache["admin-main"] = ts
	cache["staff-main"] = ts
	cache["staff-stok"] = ts
	cache["admin-grup-produk"] = ts
	cache["produk-list-admin"] = ts
	cache["produk-list-staff"] = ts
	cache["cart"] = ts
	cache["pembayaran"] = ts
	cache["pesanan"] = ts
	cache["pesanan-card"] = ts
	cache["pesanan-card-list"] = ts
	cache["pesanan-list"] = ts
	cache["pesanan-status"] = ts
	cache["toast"] = ts

	return cache, nil
}

func formatRupiah(harga decimal.Decimal) string {
	s := harga.StringFixed(0)

	negatif := ""
	if strings.HasPrefix(s, "-") {
		negatif = "-"
		s = strings.TrimPrefix(s, "-")
	}

	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}

	return negatif + "Rp" + s
}

func formatTerjual(value int64) string {
	if value < 100 {
		return strconv.FormatInt(value, 10)
	}

	if value < 1000 {
		return fmt.Sprintf("%d+", (value/100)*100)
	}

	return fmt.Sprintf("%gK+", float64(value/100)/10)
}

func formatHarga(harga uint32) string {
	s := strconv.FormatUint(uint64(harga), 10)

	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}

	return s
}

func formatTanggal(t time.Time) string {
	bulan := []string{
		"Januari", "Februari", "Maret", "April",
		"Mei", "Juni", "Juli", "Agustus",
		"September", "Oktober", "November", "Desember",
	}

	return fmt.Sprintf(
		"%02d %s %d, %s",
		t.Day(),
		bulan[t.Month()-1],
		t.Year(),
		t.Format("15:04"),
	)
}

func validateImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	const maxFileSize = 5 << 20 // 5 MB

	// Validasi ukuran
	if header.Size > maxFileSize {
		return "", errors.New("image size exceeds 5 MB")
	}

	// Baca 512 byte pertama
	buffer := make([]byte, 512)

	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}

	// Deteksi MIME type
	contentType := http.DetectContentType(buffer[:n])

	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}

	if !allowedTypes[contentType] {
		return "", errors.New("unsupported image format")
	}

	// Kembalikan posisi file ke awal
	_, err = file.Seek(0, io.SeekStart)
	if err != nil {
		return "", err
	}

	return contentType, nil
}

func buildProdukGambar(gambarList []data.ProdukGambar) []data.ProdukGambar {
	result := make([]data.ProdukGambar, 5)

	for i := range result {
		result[i].Urutan = int16(i + 1)
	}

	for _, gambar := range gambarList {
		if gambar.Urutan < 1 || gambar.Urutan > 5 {
			continue
		}

		result[gambar.Urutan-1].FilePath = gambar.FilePath
	}

	return result
}

func stringPtr(s string) *string {
	return &s
}

func hasCSRFCookie(r *http.Request) bool {
	_, err := r.Cookie("csrf_token")
	return err == nil
}

func isFetch(r *http.Request) bool {
	return r.Header.Get("X-Requested-With") == "XMLHttpRequest"
}

func formatTanggalIndonesia(t time.Time) string {
	bulan := [...]string{
		"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
		"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
	}

	return fmt.Sprintf(
		"%02d %s %d • %s",
		t.Day(),
		bulan[t.Month()-1],
		t.Year(),
		t.Format("15:04"),
	)
}
