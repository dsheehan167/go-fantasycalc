package fantasycalc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// PositionPick is the position FantasyCalc assigns to draft pick
// entries in dynasty rankings. Pick SleeperIDs are synthetic:
// "FP_<season>_<round>" for generic future picks (e.g. "FP_2026_1"
// is a 2026 1st) and "DP_<round-1>_<slot-1>" for the current year's
// specific slots (e.g. "DP_0_0" is pick 1.01).
const PositionPick = "PICK"

type tePremium string

// TE premium scoring formats. The zero value means no TE premium.
// The API rejects any other value, so these constants are the whole
// vocabulary.
const (
	TEPremiumPlus     tePremium = "te+"
	TEPremiumPlusPlus tePremium = "te++"
)

// ValuesRequest describes the league format to price values for.
// FantasyCalc computes values per format from real trades, so the
// parameters should match the league being valued.
//
// IncludeAdp asks for average draft position on each entry. There is
// no separate ADP endpoint; ADP arrives as PlayerValue.MaybeAdp on
// this response, and stays nil for players without recent draft data
// (redraft ADP fills in as draft season approaches).
type ValuesRequest struct {
	IsDynasty            bool
	NumQBs               int       // 1 = standard, 2 = superflex (default: 1)
	NumTeams             int       // league size (default: 12)
	PPR                  float64   // points per reception: 0, 0.5, or 1 (0 = standard scoring, no default)
	TEP                  tePremium // TE premium scoring (default: none)
	IncludeAdp           bool
	IncludeRosterPercent bool
}

const (
	defaultNumQBs   = 1
	defaultNumTeams = 12
)

// validate checks if the ValuesRequest fields are valid.
func (r *ValuesRequest) validate() error {
	var errs []string
	if r.NumQBs < 0 || r.NumQBs > 2 {
		errs = append(errs, "NumQBs must be 1 or 2")
	}
	if r.NumTeams < 0 {
		errs = append(errs, "NumTeams must be greater than zero")
	}
	if r.PPR < 0 || r.PPR > 1 {
		errs = append(errs, "PPR must be between 0 and 1")
	}
	if r.TEP != "" && r.TEP != TEPremiumPlus && r.TEP != TEPremiumPlusPlus {
		errs = append(errs, "TEP must be te+ or te++")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}

	return nil
}

// setDefaults applies default values to zero-valued request fields.
// PPR deliberately has no default: 0 is standard scoring, a real
// format, and quietly upgrading it to full PPR would misprice it.
func (r *ValuesRequest) setDefaults() {
	if r.NumQBs == 0 {
		r.NumQBs = defaultNumQBs
	}
	if r.NumTeams == 0 {
		r.NumTeams = defaultNumTeams
	}
}

// Player identifies one asset in the rankings: an NFL player or, in
// dynasty formats, a draft pick (Position == PositionPick). The
// cross-platform ids make joining onto league rosters direct.
type Player struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	Position       string     `json:"position"`
	SleeperID      string     `json:"sleeperId,omitempty"`
	MFLID          string     `json:"mflId,omitempty"`
	ESPNID         string     `json:"espnId,omitempty"`
	FleaflickerID  string     `json:"fleaflickerId,omitempty"`
	FFPCID         string     `json:"ffpcId,omitempty"`
	MaybeTeam      string     `json:"maybeTeam,omitempty"`
	MaybeAge       float64    `json:"maybeAge,omitempty"`
	MaybeYoe       int        `json:"maybeYoe,omitempty"` // years of experience
	MaybeBirthday  string     `json:"maybeBirthday,omitempty"`
	MaybeHeight    string     `json:"maybeHeight,omitempty"`
	MaybeWeight    int        `json:"maybeWeight,omitempty"`
	MaybeCollege   string     `json:"maybeCollege,omitempty"`
	MaybeDraftInfo *DraftInfo `json:"maybeDraftInfo,omitempty"`
}

// IsDraftPick reports whether this entry is a draft pick rather than
// an NFL player.
func (p *Player) IsDraftPick() bool {
	return p.Position == PositionPick
}

// DraftInfo is where a player was selected in their NFL draft.
type DraftInfo struct {
	Year  int `json:"year,omitempty"`
	Round int `json:"round,omitempty"`
	Pick  int `json:"pick,omitempty"`
}

// PlayerValue is one asset's market value in the requested format,
// derived from real trades across FantasyCalc's connected leagues.
type PlayerValue struct {
	Player                            Player   `json:"player"`
	Value                             int      `json:"value"`
	OverallRank                       int      `json:"overallRank"`
	PositionRank                      int      `json:"positionRank"`
	Trend30Day                        int      `json:"trend30Day"`
	RedraftValue                      int      `json:"redraftValue"`
	CombinedValue                     int      `json:"combinedValue"`
	RedraftDynastyValueDifference     int      `json:"redraftDynastyValueDifference"`
	RedraftDynastyValuePercDifference int      `json:"redraftDynastyValuePercDifference"`
	Starter                           bool     `json:"starter"`
	MaybeTier                         int      `json:"maybeTier,omitempty"`
	MaybeAdp                          *float64 `json:"maybeAdp,omitempty"`
	MaybeTradeFrequency               *float64 `json:"maybeTradeFrequency,omitempty"`
	MaybeRosterPercent                *float64 `json:"maybeRosterPercent,omitempty"`
}

// GetCurrentValues retrieves the current market values for the given
// league format from the FantasyCalc API.
// See: https://api.fantasycalc.com/values/current
func (c *Client) GetCurrentValues(ctx context.Context, request ValuesRequest) ([]*PlayerValue, error) {
	request.setDefaults()
	if err := request.validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// TEP rides on addQueryParams skipping empty values: the API
	// errors on tep= with no value, so "no TE premium" means the
	// parameter is absent entirely.
	endpoint := addQueryParams(c.buildEndpoint(endpointCurrentValues), map[string]string{
		queryParamIsDynasty:            strconv.FormatBool(request.IsDynasty),
		queryParamNumQBs:               strconv.Itoa(request.NumQBs),
		queryParamNumTeams:             strconv.Itoa(request.NumTeams),
		queryParamPPR:                  strconv.FormatFloat(request.PPR, 'f', -1, 64),
		queryParamTEP:                  string(request.TEP),
		queryParamIncludeAdp:           strconv.FormatBool(request.IncludeAdp),
		queryParamIncludeRosterPercent: strconv.FormatBool(request.IncludeRosterPercent),
	})

	var values []*PlayerValue
	by, err := c.getRequest(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("getting current values: %w", err)
	}

	if err := json.Unmarshal(by, &values); err != nil {
		return nil, fmt.Errorf("unmarshaling current values: %w", err)
	}

	if len(values) == 0 {
		return nil, errors.New("no values returned")
	}

	return values, nil
}
