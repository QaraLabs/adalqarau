package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/repository"
	"github.com/RomanVassilchenko/DACA/internal/service"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func init() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
}

func main() {
	router := mux.NewRouter()

	router.Use(loggingMiddleware)

	cfg, err := config.LoadConfig()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	dbConn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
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

	log.Info("Starting HTTP server on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.WithError(err).Fatal("HTTP server terminated")
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.WithFields(log.Fields{
			"method": r.Method,
			"url":    r.URL.String(),
			"remote": r.RemoteAddr,
		}).Info("Received request")
		next.ServeHTTP(w, r)
	})
}
