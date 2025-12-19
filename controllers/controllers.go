package controllers

import (
	"api-go-rest/models"
	"encoding/json"
	"fmt"
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Home Page")
}

func Personalidades(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Lista de Personalidades")
	json.NewEncoder(w).Encode(models.Personalidades)
}