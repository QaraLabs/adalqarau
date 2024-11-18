package service

import "context"

func (s *Service) DeleteCustomerSupplierPair(ctx context.Context, id int64) error {
	return s.repo.DeleteCustomerSupplierPair(ctx, id)
}
