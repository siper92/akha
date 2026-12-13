# Google marketing and ads APIs - examples

background: [google_research.md](google_research.md)
the full agency pipeline: [meta_examples.md](meta_examples.md) section 6

- Go, standard library only
- ⚠️ not compiled or run against live accounts, treat as a sketch
- placeholders: `CUSTOMER_ID`, `MANAGER_ID`, `PROPERTY_ID`, `ACCESS_TOKEN`, `DEV_TOKEN`

## 1. raw calls

### 1.1 refresh an access token

```sh
curl -s https://oauth2.googleapis.com/token \
  -d client_id=CLIENT_ID \
  -d client_secret=CLIENT_SECRET \
  -d refresh_token=REFRESH_TOKEN \
  -d grant_type=refresh_token
```

answer: `{"access_token": "...", "expires_in": 3599}`

### 1.2 Google Ads - campaign report

```sh
curl -s https://googleads.googleapis.com/v26/customers/CUSTOMER_ID/googleAds:search \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -H "developer-token: DEV_TOKEN" \
  -H "login-customer-id: MANAGER_ID" \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT campaign.name, metrics.impressions, metrics.clicks, metrics.cost_micros FROM campaign WHERE segments.date DURING LAST_30_DAYS"}'
```

answer

```json
{
  "results": [
    {
      "campaign": {"resourceName": "customers/1/campaigns/5", "name": "brand"},
      "metrics": {"impressions": "3400", "clicks": "120", "costMicros": "45600000"}
    }
  ],
  "nextPageToken": ""
}
```

### 1.3 GA4 - sessions by source

```sh
curl -s https://analyticsdata.googleapis.com/v1beta/properties/PROPERTY_ID:runReport \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "dateRanges": [{"startDate": "30daysAgo", "endDate": "today"}],
    "dimensions": [{"name": "sessionSource"}],
    "metrics": [{"name": "sessions"}, {"name": "keyEvents"}]
  }'
```

answer

```json
{
  "dimensionHeaders": [{"name": "sessionSource"}],
  "metricHeaders": [{"name": "sessions"}, {"name": "keyEvents"}],
  "rows": [
    {"dimensionValues": [{"value": "google"}], "metricValues": [{"value": "812"}, {"value": "31"}]}
  ]
}
```

## 2. the shared contract

One small interface per agency role. The same block is used by the Meta adapter.

```go
package marketing

import "context"

type Campaign struct {
	Name        string
	DailyBudget float64
}

type Row struct {
	Campaign    string
	Impressions int64
	Clicks      int64
	Spend       float64
}

type Finding struct {
	Source string
	Title  string
	Detail string
	URL    string
}

type CampaignAPI interface {
	CreateCampaign(ctx context.Context, account string, c Campaign) (string, error)
}

type ReportAPI interface {
	Report(ctx context.Context, account, since, until string) ([]Row, error)
}

type ResearchAPI interface {
	Research(ctx context.Context, account, term, country string) ([]Finding, error)
}

type Platform interface {
	CampaignAPI
	ReportAPI
	ResearchAPI
}
```

## 3. the Google adapter

### 3.1 client and one http helper

```go
package google

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"akha/marketing"
)

const adsBase = "https://googleads.googleapis.com/v26/customers/"

var ErrAPI = errors.New("google api")

var _ marketing.Platform = (*Client)(nil)

type Client struct {
	HTTP          *http.Client
	Token         string
	DevToken      string
	LoginCustomer string
}

func New(token, devToken, loginCustomer string) *Client {
	return &Client{HTTP: http.DefaultClient, Token: token, DevToken: devToken, LoginCustomer: loginCustomer}
}

func (c *Client) post(ctx context.Context, url string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("developer-token", c.DevToken)
	if c.LoginCustomer != "" {
		req.Header.Set("login-customer-id", c.LoginCustomer)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		msg, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%w: %s: %s", ErrAPI, res.Status, msg)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
```

### 3.2 data analyst - Report with GAQL

- `,string` reads the numbers that Google sends as JSON strings
- cost comes in micros and is turned into currency units
- the loop follows `nextPageToken`

```go
type searchRequest struct {
	Query     string `json:"query"`
	PageToken string `json:"pageToken,omitempty"`
}

type searchResponse struct {
	Results []struct {
		Campaign struct {
			Name string `json:"name"`
		} `json:"campaign"`
		Metrics struct {
			Impressions int64 `json:"impressions,string"`
			Clicks      int64 `json:"clicks,string"`
			CostMicros  int64 `json:"costMicros,string"`
		} `json:"metrics"`
	} `json:"results"`
	NextPageToken string `json:"nextPageToken"`
}

func (c *Client) Report(ctx context.Context, account, since, until string) ([]marketing.Row, error) {
	req := searchRequest{Query: fmt.Sprintf(
		"SELECT campaign.name, metrics.impressions, metrics.clicks, metrics.cost_micros "+
			"FROM campaign WHERE segments.date BETWEEN '%s' AND '%s'", since, until)}
	var rows []marketing.Row
	for {
		var res searchResponse
		if err := c.post(ctx, adsBase+account+"/googleAds:search", req, &res); err != nil {
			return nil, err
		}
		for _, r := range res.Results {
			rows = append(rows, marketing.Row{
				Campaign:    r.Campaign.Name,
				Impressions: r.Metrics.Impressions,
				Clicks:      r.Metrics.Clicks,
				Spend:       float64(r.Metrics.CostMicros) / 1e6,
			})
		}
		if res.NextPageToken == "" {
			return rows, nil
		}
		req.PageToken = res.NextPageToken
	}
}
```

### 3.3 campaign manager - CreateCampaign

Two calls: first the budget, then the campaign that points to it. The campaign starts paused.

```go
type mutateRequest struct {
	Operations []operation `json:"operations"`
}

type operation struct {
	Create map[string]any `json:"create"`
}

type mutateResponse struct {
	Results []struct {
		ResourceName string `json:"resourceName"`
	} `json:"results"`
}

func (c *Client) create(ctx context.Context, account, resource string, fields map[string]any) (string, error) {
	var res mutateResponse
	req := mutateRequest{Operations: []operation{{Create: fields}}}
	if err := c.post(ctx, adsBase+account+"/"+resource+":mutate", req, &res); err != nil {
		return "", err
	}
	if len(res.Results) == 0 {
		return "", fmt.Errorf("%w: empty mutate result", ErrAPI)
	}
	return res.Results[0].ResourceName, nil
}

func (c *Client) CreateCampaign(ctx context.Context, account string, in marketing.Campaign) (string, error) {
	budget, err := c.create(ctx, account, "campaignBudgets", map[string]any{
		"name":           in.Name + " budget",
		"amountMicros":   fmt.Sprint(int64(in.DailyBudget * 1e6)),
		"deliveryMethod": "STANDARD",
	})
	if err != nil {
		return "", err
	}
	return c.create(ctx, account, "campaigns", map[string]any{
		"name":                           in.Name,
		"status":                         "PAUSED",
		"advertisingChannelType":         "SEARCH",
		"campaignBudget":                 budget,
		"manualCpc":                      map[string]any{},
		"containsEuPoliticalAdvertising": "DOES_NOT_CONTAIN_EU_POLITICAL_ADVERTISING",
	})
}
```

### 3.4 competitor researcher - Research with Keyword Planner

Google has no public "competitor ads" API, so the researcher collects demand and competition per keyword.

- geo ids: `2840` United States, `2276` Germany
- language `1000` is English

```go
var geo = map[string]string{"US": "2840", "DE": "2276"}

type ideasResponse struct {
	Results []struct {
		Text    string `json:"text"`
		Metrics struct {
			AvgMonthlySearches int64  `json:"avgMonthlySearches,string"`
			Competition        string `json:"competition"`
		} `json:"keywordIdeaMetrics"`
	} `json:"results"`
}

func (c *Client) Research(ctx context.Context, account, term, country string) ([]marketing.Finding, error) {
	id, ok := geo[country]
	if !ok {
		return nil, fmt.Errorf("%w: unknown country %q", ErrAPI, country)
	}
	req := map[string]any{
		"language":           "languageConstants/1000",
		"geoTargetConstants": []string{"geoTargetConstants/" + id},
		"keywordPlanNetwork": "GOOGLE_SEARCH",
		"keywordSeed":        map[string]any{"keywords": []string{term}},
	}
	var res ideasResponse
	if err := c.post(ctx, adsBase+account+":generateKeywordIdeas", req, &res); err != nil {
		return nil, err
	}
	out := make([]marketing.Finding, 0, len(res.Results))
	for _, r := range res.Results {
		out = append(out, marketing.Finding{
			Source: "google keyword planner",
			Title:  r.Text,
			Detail: fmt.Sprintf("%d searches per month, competition %s", r.Metrics.AvgMonthlySearches, r.Metrics.Competition),
		})
	}
	return out, nil
}
```

## 4. what to try next

- add `"validateOnly": true` to `mutateRequest` for dry runs
- add a GA4 `runReport` method so the analyst can join spend with site results
- swap `googleAds:search` for `googleAds:searchStream` on large accounts
