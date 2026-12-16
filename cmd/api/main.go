package main

import (
	"gestao-gasto-pessoal/config"
	"gestao-gasto-pessoal/internal/gasto"
	"gestao-gasto-pessoal/internal/health"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)




func main() {
	err := godotenv.Load()

	if(err != nil){
		log.Fatal("ERRO AO CARREGAR VARIAVEL AMBIENTE")
	}

	databaseUrl := os.Getenv("DATABASE_URL")

	//para habilitar o cors 
	allowedHeaders := handlers.AllowedHeaders([]string{"X-Requested-With"})
    allowedOrigins := handlers.AllowedOrigins([]string{"*"})
    allowedMethods := handlers.AllowedMethods([]string{"GET", "HEAD", "POST", "PUT", "DELETE", "OPTIONS"})


	db := config.SetupDB(databaseUrl)

	r := mux.NewRouter()

	health.RegisterRoutes(r)

	gastoHandler := gasto.NewHandler(db)
	gasto.RegisterRoutes(r, gastoHandler)

	log.Printf("Servidor rodando na porta 9191")

	if err := http.ListenAndServe(":9191",handlers.CORS(allowedOrigins,allowedHeaders,allowedMethods)(r)); err != nil {
		log.Fatal(err)
	}
	


}