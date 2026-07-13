package fantasycalc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// TrendRequest describes the format family and trailing window to
// fetch value trends for. Trends exist per dynasty/QB-count family
// only: unlike current values, the API silently ignores ppr and
// numTeams, so there is no per-scoring or per-league-size variant.
type TrendRequest struct {
	IsDynasty bool
	NumQBs    int // 1 = standard, 2 = superflex (default: 1)
	LastXDays int // trailing window in days (default: 30, matching the API's own default)
}

const defaultLastXDays = 30

// validate checks if the TrendRequest fields are valid.
func (r *TrendRequest) validate() error {
	var errs []string
	if r.NumQBs < 0 || r.NumQBs > 2 {
		errs = append(errs, "NumQBs must be 1 or 2")
	}
	if r.LastXDays < 0 {
		errs = append(errs, "LastXDays must be greater than or equal to zero")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}

	return nil
}

// setDefaults applies default values to zero-valued request fields.
func (r *TrendRequest) setDefaults() {
	if r.NumQBs == 0 {
		r.NumQBs = defaultNumQBs
	}
	if r.LastXDays == 0 {
		r.LastXDays = defaultLastXDays
	}
}

// PlayerValueTrend is one asset's change in market value over the
// requested window, in the same units as PlayerValue.Value. Positive
// means the market moved toward the player. Interpret magnitude
// against the player's current value, not on its own.
type PlayerValueTrend struct {
	Player Player `json:"player"`
	Change int    `json:"value"`
}

// GetValueTrends retrieves each asset's change in market value over
// the trailing window for the given format family from the
// FantasyCalc API. Results come back sorted risers first, biggest
// fallers last.
// See: https://api.fantasycalc.com/players/values/trend
func (c *Client) GetValueTrends(ctx context.Context, request TrendRequest) ([]*PlayerValueTrend, error) {
	request.setDefaults()
	if err := request.validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	endpoint := addQueryParams(c.buildEndpoint(endpointValueTrends), map[string]string{
		queryParamIsDynasty: strconv.FormatBool(request.IsDynasty),
		queryParamNumQBs:    strconv.Itoa(request.NumQBs),
		queryParamLastXDays: strconv.Itoa(request.LastXDays),
	})

	var trends []*PlayerValueTrend
	by, err := c.getRequest(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("getting value trends: %w", err)
	}

	if err := json.Unmarshal(by, &trends); err != nil {
		return nil, fmt.Errorf("unmarshaling value trends: %w", err)
	}

	if len(trends) == 0 {
		return nil, errors.New("no trends returned")
	}

	return trends, nil
}
