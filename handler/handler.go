package handler

import (
	"bank/errs"
	"bank/logs"
	"encoding/json"
	"fmt"
	"net/http"
)

func handleError(w http.ResponseWriter, err error) {
	switch e := err.(type) {
	case errs.AppError:
		w.WriteHeader(e.Code)
		fmt.Fprint(w, e)
	case error:
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, e)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logs.Error(err)
	}
}
