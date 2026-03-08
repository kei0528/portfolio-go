package main

import (
	"fmt"
	"kei0528/portfolio-go/views"
	"net/http"
	"os"

	"github.com/a-h/templ"
)

func main() {
  port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
  http.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("./public"))))
  http.Handle("/", templ.Handler(views.HomePage()))

fmt.Println("Server started on port", port)
http.ListenAndServe(":"+port, nil)
}
