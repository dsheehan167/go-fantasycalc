package fantasycalc

import (
	"fmt"
	"net/url"
)

const (
	endpointBaseURL = "https://api.fantasycalc.com"

	endpointCurrentValues = "/values/current"
	endpointValueTrends   = "/players/values/trend"

	// Query parameters
	queryParamIsDynasty            = "isDynasty"
	queryParamNumQBs               = "numQbs"
	queryParamNumTeams             = "numTeams"
	queryParamPPR                  = "ppr"
	queryParamTEP                  = "tep"
	queryParamIncludeAdp           = "includeAdp"
	queryParamIncludeRosterPercent = "includeRosterPercent"
	queryParamLastXDays            = "lastXDays"
)

func (c *Client) buildEndpoint(template string, args ...interface{}) string {
	return c.baseURL + fmt.Sprintf(template, args...)
}

// addQueryParams adds query parameters to an endpoint URL
func addQueryParams(endpoint string, params map[string]string) string {
	if len(params) == 0 {
		return endpoint
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return endpoint
	}

	q := u.Query()
	for key, value := range params {
		if value != "" {
			q.Add(key, value)
		}
	}

	u.RawQuery = q.Encode()
	return u.String()
}
