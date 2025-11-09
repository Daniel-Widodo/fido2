package pkg

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

func CopyRequestBody(r *http.Request) (string, error) {
	// Baca isi body request
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", fmt.Errorf("failed readall body: %w", err)
	}

	// Reset ulang body agar masih bisa dibaca oleh FinishRegistration
	r.Body = io.NopCloser(bytes.NewBuffer(body))

	return string(body), nil
}
