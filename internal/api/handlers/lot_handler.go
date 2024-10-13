// internal/api/handlers/lot_handler.go
package handlers

import (
	"context"
	"log"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/RomanVassilchenko/DACA/pkg/db"
)

type LotService struct {
	repo *db.LotRepository
}

func NewLotService(repo *db.LotRepository) *LotService {
	return &LotService{repo: repo}
}

func (s *LotService) FetchAndSaveLots(ctx context.Context, lots []models.Lot) error {
	var filteredLots []models.Lot

	// Filter lots based on the amount > 10,000,000 condition
	for _, lot := range lots {
		if lot.Amount > 10000000 {
			filteredLots = append(filteredLots, lot)
		}
	}

	// Log the number of lots that meet the condition
	log.Printf("Filtered %d lots with amount > 10,000,000", len(filteredLots))

	// Save the filtered lots to the database
	for _, lot := range filteredLots {
		if err := s.repo.InsertLot(ctx, lot); err != nil {
			return err
		}
	}
	return nil
}
