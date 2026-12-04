# Meta marketing and ads APIs - examples

background: [meta_research.md](meta_research.md)
the Google adapter: [google_examples.md](google_examples.md)

- Go, standard library only
- ⚠️ not compiled or run against live accounts, treat as a sketch
- placeholders: `AD_ACCOUNT_ID`, `PIXEL_ID`, `ACCESS_TOKEN`

## 1. raw calls

### 1.1 list campaigns

```sh
curl -s -G https://graph.facebook.com/v26.0/act_AD_ACCOUNT_ID/campaigns \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -d fields=name,status,objective
```

answer

```json
{
  "data": [{"id": "1200", "name": "spring sale", "status": "PAUSED", "objective": "OUTCOME_TRAFFIC"}],
  "paging": {"cursors": {"before": "...", "after": "..."}}
}
```

### 1.2 insights per campaign

```sh
curl -s -G https://graph.facebook.com/v26.0/act_AD_ACCOUNT_ID/insights \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -d level=campaign \
  -d fields=campaign_name,impressions,clicks,spend \
  -d date_preset=last_30d
```

answer

```json
{
  "data": [{"campaign_name": "spring sale", "impressions": "3400", "clicks": "120", "spend": "45.60"}],
  "paging": {}
}
```

### 1.3 ad library search

```sh
curl -s -G https://graph.facebook.com/v26.0/ads_archive \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  --data-urlencode 'search_terms=running shoes' \
  --data-urlencode 'ad_reached_countries=["DE"]' \
  -d ad_type=ALL \
  -d ad_active_status=ACTIVE \
  -d fields=page_name,ad_creative_bodies,ad_delivery_start_time,ad_snapshot_url
```

### 1.4 conversions api - one purchase

`em` is the SHA-256 of the lower case, trimmed email.

```sh
curl -s https://graph.facebook.com/v26.0/PIXEL_ID/events \
  -H "Authorization: Bearer ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "data": [{
      "event_name": "Purchase",
      "event_time": 1796400000,
      "event_id": "order-1001",
      "action_source": "website",
      "user_data": {"em": ["<sha256 of email>"]},
      "custom_data": {"currency": "EUR", "value": 59.90}
    }]
  }'
```

## 2. the shared contract

Same block as in the Google examples.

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

## 3. the Meta adapter

### 3.1 client and one http helper

- `GET` puts parameters in the query, `POST` sends them as a form
- `next` lets the caller follow a full paging url

```go
package meta

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"akha/marketing"
)

const graph = "https://graph.facebook.com/v26.0/"

var ErrAPI = errors.New("meta api")

var _ marketing.Platform = (*Client)(nil)

type Client struct {
	HTTP  *http.Client
	Token string
}

func New(token string) *Client {
	return &Client{HTTP: http.DefaultClient, Token: token}
}

func (c *Client) call(ctx context.Context, method, target string, params url.Values, out any) error {
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader(params.Encode())
	} else if len(params) > 0 {
		target += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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

type paging struct {
	Next string `json:"next"`
}
```

### 3.2 data analyst - Report with Insights

- `,string` reads the numbers that Meta sends as JSON strings
- the loop follows `paging.next`

```go
type insightsResponse struct {
	Data []struct {
		Campaign    string  `json:"campaign_name"`
		Impressions int64   `json:"impressions,string"`
		Clicks      int64   `json:"clicks,string"`
		Spend       float64 `json:"spend,string"`
	} `json:"data"`
	Paging paging `json:"paging"`
}

func (c *Client) Report(ctx context.Context, account, since, until string) ([]marketing.Row, error) {
	target := graph + "act_" + account + "/insights"
	params := url.Values{
		"level":      {"campaign"},
		"fields":     {"campaign_name,impressions,clicks,spend"},
		"time_range": {fmt.Sprintf(`{"since":%q,"until":%q}`, since, until)},
	}
	var rows []marketing.Row
	for target != "" {
		var res insightsResponse
		if err := c.call(ctx, http.MethodGet, target, params, &res); err != nil {
			return nil, err
		}
		for _, d := range res.Data {
			rows = append(rows, marketing.Row{
				Campaign:    d.Campaign,
				Impressions: d.Impressions,
				Clicks:      d.Clicks,
				Spend:       d.Spend,
			})
		}
		target, params = res.Paging.Next, nil
	}
	return rows, nil
}
```

### 3.3 campaign manager - CreateCampaign

One call. The budget sits on the campaign, in cents. The campaign starts paused.
A campaign alone does not deliver - ad set, creative and ad come next (research doc 5.2).

```go
func (c *Client) CreateCampaign(ctx context.Context, account string, in marketing.Campaign) (string, error) {
	params := url.Values{
		"name":                  {in.Name},
		"objective":             {"OUTCOME_TRAFFIC"},
		"status":                {"PAUSED"},
		"special_ad_categories": {"[]"},
		"daily_budget":          {fmt.Sprint(int64(in.DailyBudget * 100))},
		"bid_strategy":          {"LOWEST_COST_WITHOUT_CAP"},
	}
	var res struct {
		ID string `json:"id"`
	}
	if err := c.call(ctx, http.MethodPost, graph+"act_"+account+"/campaigns", params, &res); err != nil {
		return "", err
	}
	return res.ID, nil
}
```

### 3.4 competitor researcher - Research with the Ad Library

`account` is not used, the Ad Library is public data.

```go
type archiveResponse struct {
	Data []struct {
		Page   string   `json:"page_name"`
		Bodies []string `json:"ad_creative_bodies"`
		Start  string   `json:"ad_delivery_start_time"`
		URL    string   `json:"ad_snapshot_url"`
	} `json:"data"`
}

func (c *Client) Research(ctx context.Context, _, term, country string) ([]marketing.Finding, error) {
	params := url.Values{
		"search_terms":         {term},
		"ad_reached_countries": {fmt.Sprintf("[%q]", country)},
		"ad_type":              {"ALL"},
		"ad_active_status":     {"ACTIVE"},
		"fields":               {"page_name,ad_creative_bodies,ad_delivery_start_time,ad_snapshot_url"},
	}
	var res archiveResponse
	if err := c.call(ctx, http.MethodGet, graph+"ads_archive", params, &res); err != nil {
		return nil, err
	}
	out := make([]marketing.Finding, 0, len(res.Data))
	for _, d := range res.Data {
		out = append(out, marketing.Finding{
			Source: "meta ad library",
			Title:  d.Page,
			Detail: "running since " + d.Start + ": " + strings.Join(d.Bodies, " | "),
			URL:    d.URL,
		})
	}
	return out, nil
}
```

## 4. the agency roles

Each role is a Go type that holds only the interface it needs.

```go
package agency

import (
	"context"

	"akha/marketing"
)

type CompetitorResearcher struct {
	API marketing.ResearchAPI
}

func (r CompetitorResearcher) Scan(ctx context.Context, account, term, country string) ([]marketing.Finding, error) {
	return r.API.Research(ctx, account, term, country)
}

type DataAnalyst struct {
	API marketing.ReportAPI
}

type Summary struct {
	Spend float64
	CTR   float64
	Best  string
}

func (a DataAnalyst) Summarize(ctx context.Context, account, since, until string) (Summary, error) {
	rows, err := a.API.Report(ctx, account, since, until)
	if err != nil {
		return Summary{}, err
	}
	var s Summary
	var impressions, clicks, top int64
	for _, r := range rows {
		s.Spend += r.Spend
		impressions += r.Impressions
		clicks += r.Clicks
		if r.Clicks > top {
			top, s.Best = r.Clicks, r.Campaign
		}
	}
	if impressions > 0 {
		s.CTR = float64(clicks) / float64(impressions)
	}
	return s, nil
}

type CampaignManager struct {
	API marketing.CampaignAPI
}

func (m CampaignManager) Launch(ctx context.Context, account, name string, budget float64) (string, error) {
	return m.API.CreateCampaign(ctx, account, marketing.Campaign{Name: name, DailyBudget: budget})
}
```

## 5. the team

```go
type Team struct {
	Researcher CompetitorResearcher
	Analyst    DataAnalyst
	Manager    CampaignManager
}

func NewTeam(p marketing.Platform) Team {
	return Team{
		Researcher: CompetitorResearcher{API: p},
		Analyst:    DataAnalyst{API: p},
		Manager:    CampaignManager{API: p},
	}
}
```

## 6. one big example - the pipeline

Steps: research the market, read last month, launch a paused campaign with a budget based on the results.
The same code runs on both platforms.

```go
type Brief struct {
	Account string
	Term    string
	Country string
	Since   string
	Until   string
}

type Result struct {
	Findings []marketing.Finding
	Summary  Summary
	Campaign string
}

func (t Team) Run(ctx context.Context, b Brief) (Result, error) {
	findings, err := t.Researcher.Scan(ctx, b.Account, b.Term, b.Country)
	if err != nil {
		return Result{}, err
	}
	summary, err := t.Analyst.Summarize(ctx, b.Account, b.Since, b.Until)
	if err != nil {
		return Result{}, err
	}
	budget := 10.0
	if summary.CTR > 0.02 {
		budget = 20.0
	}
	id, err := t.Manager.Launch(ctx, b.Account, b.Term+" "+b.Until, budget)
	if err != nil {
		return Result{}, err
	}
	return Result{Findings: findings, Summary: summary, Campaign: id}, nil
}
```

```go
func main() {
	ctx := context.Background()
	teams := map[string]agency.Team{
		"google": agency.NewTeam(google.New(googleToken, devToken, managerID)),
		"meta":   agency.NewTeam(meta.New(metaToken)),
	}
	accounts := map[string]string{"google": "1234567890", "meta": "9876543210"}
	for name, team := range teams {
		res, err := team.Run(ctx, agency.Brief{
			Account: accounts[name],
			Term:    "running shoes",
			Country: "DE",
			Since:   "2026-11-01",
			Until:   "2026-11-30",
		})
		if err != nil {
			slog.Error("pipeline", "platform", name, "err", err)
			continue
		}
		slog.Info("pipeline", "platform", name, "findings", len(res.Findings), "ctr", res.Summary.CTR, "campaign", res.Campaign)
	}
}
```

## 7. what to try next

- add ad set, creative and ad creation behind `CampaignAPI`
- add a Conversions API sender as a fourth small interface
- read `X-Business-Use-Case-Usage` in `call` and slow down before the limit
