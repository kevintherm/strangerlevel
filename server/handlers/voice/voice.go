// Package voice serves the voice notes of a contact's chat to its two
// people. A stranger's voice notes never come here: they stay encrypted on
// the socket.
package voice

import (
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/device"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	seq, err := strconv.Atoi(r.PathValue("seq"))
	id := device.ID(r)
	if err != nil || id == "" {
		return web.Abort(http.StatusNotFound)
	}
	who, _ := models.NewContacts(r).Who(id)
	audio, ok := models.Voice(r, who, seq)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return web.Stream(func(w io.Writer) error {
		_, err := w.Write(audio)
		return err
	}).WithHeader("Content-Type", "application/octet-stream").WithHeader("Cache-Control", "private, max-age=31536000, immutable")
}
