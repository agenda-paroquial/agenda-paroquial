package handler

import (
 "net/http"

 "github.com/paroquia/agenda-paroquial/server"
)

var app server.Handler

func Handler(w http.ResponseWriter, r *http.Request) {
 app.ServeHTTP(w, r)
}
