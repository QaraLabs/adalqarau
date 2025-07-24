package unload_excel

import (
	pb "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
)

type Implementation struct {
	pb.UnimplementedUnloadExcelServiceServer
	svc *unload_excel.Service
}

func NewUnloadExcelServiceServer(svc *unload_excel.Service) *Implementation {
	return &Implementation{svc: svc}
}
