package handler

import (
	"encoding/json"
	"go-web-scaffold/pkg/response"
	"io"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func HealthCheck(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	response.OK(w, map[string]string{
		"status": "ok",
	})
}

func ParseJSON(r *http.Request, target interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	return json.Unmarshal(body, target)
}

func ParseAndValidate(r *http.Request, target Validatable) error {
	if err := ParseJSON(r, target); err != nil {
		return err
	}
	return target.Validate()
}

type Validatable interface {
	Validate() error
}
