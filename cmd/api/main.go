package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/repository"
	"github.com/RomanVassilchenko/DACA/internal/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	router := mux.NewRouter()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	dbConn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	contractRepo := repository.NewContractRepository(dbConn)
	contractService := service.NewContractService(contractRepo)

	pairRepo := repository.NewCustomerSupplierPairRepository(dbConn)
	pairService := service.NewCustomerSupplierPairService(pairRepo)

	router.HandleFunc("/v1/contract_diff", contractService.HandleContractDiffRequest).Methods("GET")

	router.HandleFunc("/v1/contract_diff/{id}", contractService.HandleDeleteContract).Methods("DELETE")

	router.HandleFunc("/v1/customer_supplier_pair", pairService.HandleCustomerSupplierPairRequest).Methods("GET")

	router.HandleFunc("/v1/customer_supplier_pair/{id}", pairService.HandleDeleteCustomerSupplierPair).Methods("DELETE")

	log.Println("Starting HTTP server on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
