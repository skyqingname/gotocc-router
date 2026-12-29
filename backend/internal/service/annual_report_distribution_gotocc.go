package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"
)

type AnnualDistribution struct {
	Pulse    AnnualSitePulse `json:"pulse"`
	Days     []float64       `json:"days"`
	Requests []float64       `json:"requests"`
	Tokens   []float64       `json:"tokens"`
	Models   []float64       `json:"models"`
}

type annualCacheEntry struct {
	data    *AnnualDistribution
	expires time.Time
}

func (s *AnnualReportService) distribution(ctx context.Context, p AnnualPeriod) (*AnnualDistribution, error) {
	key := fmt.Sprintf("gotocc:annual_report:percentiles:%d:%t", p.Year, p.End.Equal(p.Start.AddDate(1, 0, 0)))
	value, err, _ := s.loads.Do(key, func() (any, error) {
		if memo, ok := s.distributions.Load(key); ok {
			entry := memo.(annualCacheEntry)
			if time.Now().Before(entry.expires) {
				return entry.data, nil
			}
		}
		if s.redis != nil {
			if raw, err := s.redis.Get(ctx, key).Bytes(); err == nil {
				var data AnnualDistribution
				if json.Unmarshal(raw, &data) == nil {
					return &data, nil
				}
			}
		}
		data, err := s.repo.Distribution(ctx, p)
		if err != nil {
			return nil, err
		}
		ttl := time.Duration(annualPercentilesTTLMinutes) * time.Minute
		if s.redis != nil {
			raw, err := json.Marshal(data)
			if err != nil {
				return nil, err
			}
			if s.redis.Set(ctx, key, raw, ttl).Err() == nil {
				return data, nil
			}
		}
		s.distributions.Store(key, annualCacheEntry{data: data, expires: time.Now().Add(ttl)})
		return data, nil
	})
	if err != nil {
		return nil, err
	}
	return value.(*AnnualDistribution), nil
}

// Report the lower edge for tied values. A value above the 99th cut is capped at 99.9.
func annualPercentile(cuts []float64, value int64) float64 {
	if len(cuts) == 0 {
		return 0
	}
	x := float64(value)
	i := sort.SearchFloat64s(cuts, x)
	if i == 0 {
		return 0
	}
	if i == len(cuts) {
		return 99.9
	}
	return math.Round(10*(float64(i-1)+(x-cuts[i-1])/(cuts[i]-cuts[i-1]))) / 10
}
