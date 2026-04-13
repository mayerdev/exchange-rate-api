package rates

import (
	"exchange-rate-api/internal/cache"
	"exchange-rate-api/internal/erapi"
	"fmt"
)

type Service struct {
	cache  *cache.Cache
	client *erapi.Client
}

func NewService(c *cache.Cache, cl *erapi.Client) *Service {
	return &Service{cache: c, client: cl}
}

func (s *Service) GetRate(base, quote string) (float64, error) {
	rates, err := s.cache.Load()
	if err != nil {
		return 0, err
	}

	if rates == nil {
		rates, err = s.client.FetchRates()
		if err != nil {
			return 0, err
		}

		_ = s.cache.Save(rates)
	}

	baseRate, ok := rates[base]
	if !ok {
		return 0, fmt.Errorf("unsupported currency code: %s", base)
	}

	quoteRate, ok := rates[quote]
	if !ok {
		return 0, fmt.Errorf("unsupported currency code: %s", quote)
	}

	return quoteRate / baseRate, nil
}
