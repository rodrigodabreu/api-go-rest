package main

import (
	"api-go-rest/models"
	"api-go-rest/routes"
	"fmt"
)

func main() {
	models.Personalidades = []models.Personalidade{
		{Nome: "Renato Gaúcho", Historia: "Ex-jogador e técnico brasileiro"},
		{Nome: "Mário Sérgio", Historia: "Jogador e comentarista brasileiro"},
	}

	fmt.Println("Hello, World!")
	routes.HandleRequest()
}