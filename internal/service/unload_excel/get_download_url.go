package unload_excel

import "context"

func (s *Service) GetDownloadURL(ctx context.Context, unloadId int64) (string, error) {
	url, err := s.repo.GetDownloadURL(ctx, unloadId)
	if err != nil {
		return "", err
	}
	return url, nil
}
