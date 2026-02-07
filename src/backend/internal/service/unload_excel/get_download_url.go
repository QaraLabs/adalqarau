package unload_excel

import "context"

func (s *Service) GetDownloadURL(ctx context.Context, unloadID int64) (string, error) {
	url, err := s.repo.GetDownloadURL(ctx, unloadID)
	if err != nil {
		return "", err
	}
	return url, nil
}
