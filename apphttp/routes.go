package apphttp

import (
	"fmt"
	"net/http"
)

func StartHttpServer(port int, h Handler) {
	http.Handle("/", http.FileServer(http.Dir("static")))

	http.HandleFunc("/passkey/register/begin", h.beginRegistration)
	http.HandleFunc("/passkey/register/finish", h.finishRegistration)
	http.HandleFunc("/passkey/login/begin", h.BeginLogin)
	http.HandleFunc("/passkey/login/finish", h.finishLogin)

	fmt.Println("Server running at http://localhost:8080")

	http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}
