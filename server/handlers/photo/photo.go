// Package photo handles uploading, deleting, and serving symmetric Lv 1–4
// progressive-unblur avatars.
package photo

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	domain "app/domain/photo"
	"app/handlers/device"
	"app/models"
	"app/services"
)

func Upload(r *web.Request) *web.Response {
	id := device.ID(r)
	if id == "" {
		return web.Abort(http.StatusUnauthorized)
	}
	raw, err := readUpload(r)
	if err != nil {
		if errors.Is(err, domain.ErrTooLarge) {
			return web.JSON(map[string]any{"error": "too-large"}).WithStatus(http.StatusRequestEntityTooLarge)
		}
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(http.StatusBadRequest)
	}
	variants, err := domain.Process(raw)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, domain.ErrTooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		return web.JSON(map[string]any{"error": err.Error()}).WithStatus(status)
	}
	who, _ := models.NewContacts(r).Who(id)
	if err := models.PutPhoto(r, who, variants); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	services.From(r).Realtime.PhotoChanged(who)

	return web.JSON(map[string]any{"has": true}).WithHeader("Cache-Control", "no-store")
}

func Remove(r *web.Request) *web.Response {
	id := device.ID(r)
	if id == "" {
		return web.Abort(http.StatusUnauthorized)
	}
	who, _ := models.NewContacts(r).Who(id)
	if err := models.DeletePhoto(r, who); err != nil {
		return web.Abort(http.StatusInternalServerError)
	}
	services.From(r).Realtime.PhotoChanged(who)

	return web.JSON(map[string]any{"has": false}).WithHeader("Cache-Control", "no-store")
}

func Me(r *web.Request) *web.Response {
	id := device.ID(r)
	if id == "" {
		return web.Abort(http.StatusUnauthorized)
	}
	who, _ := models.NewContacts(r).Who(id)
	data, ok := models.GetPhoto(r, who, 4)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return jpegResponse(data)
}

func Peer(r *web.Request) *web.Response {
	id := device.ID(r)
	if id == "" {
		return web.Abort(http.StatusNotFound)
	}
	otherWho, lv, ok := services.From(r).Realtime.PeerPhotoOwner(id)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	data, ok := models.GetPhoto(r, otherWho, lv)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return jpegResponse(data)
}

func Contact(r *web.Request) *web.Response {
	cid, err := strconv.Atoi(r.PathValue("id"))
	id := device.ID(r)
	if err != nil || id == "" {
		return web.Abort(http.StatusNotFound)
	}
	who, _ := models.NewContacts(r).Who(id)
	data, ok := models.ContactPhoto(r, who, cid)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return jpegResponse(data)
}

func jpegResponse(data []byte) *web.Response {
	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}).WithHeader("Content-Type", "image/jpeg").WithHeader("Cache-Control", "no-store")
}

func readUpload(r *web.Request) ([]byte, error) {
	if r.MultipartForm != nil {
		if files := r.MultipartForm.File["file"]; len(files) > 0 {
			f, err := files[0].Open()
			if err != nil {
				return nil, domain.ErrInvalid
			}
			defer f.Close()
			return readCapped(f)
		}
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(domain.MaxBytes + 4096); err != nil {
			return nil, domain.ErrInvalid
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			return nil, domain.ErrInvalid
		}
		defer f.Close()
		return readCapped(f)
	}
	return readCapped(r.Body)
}

func readCapped(rd io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(rd, domain.MaxBytes+1))
	if err != nil {
		return nil, domain.ErrInvalid
	}
	if len(raw) > domain.MaxBytes {
		return nil, domain.ErrTooLarge
	}
	return raw, nil
}
