# Google marketing and ads APIs - research

checked on 2026-12-04
examples: [google_examples.md](google_examples.md)

## 1. the big picture

Google has no single "marketing API". It is a family of separate APIs that share one login system (OAuth 2.0).

Three questions cover most marketing work:

- where do I spend money? - Google Ads API
- what did visitors do on my site? - Google Analytics Data API (GA4)
- how do people find me for free? - Search Console API, Business Profile APIs

Start with Google Ads API and GA4. The rest are add-ons.

## 2. the API family

paid ads
- Google Ads API - Search, Display, YouTube, Shopping, Performance Max, Demand Gen campaigns
- Display & Video 360 API - programmatic buying for large advertisers
- Campaign Manager 360 API - ad serving and cross-channel tracking
- Search Ads 360 Reporting API - reporting across search engines

measurement
- Google Analytics Data API - GA4 reports (sessions, conversions, revenue)
- Google Analytics Admin API - manage GA4 properties, streams, key events
- Data Manager API - upload first party data (audiences, conversions) to Google ad products

organic and local
- Search Console API - search queries, clicks, positions for a site
- Business Profile APIs - locations, reviews, local posts
- YouTube Data API and YouTube Analytics API - channel content and stats

shopping
- Merchant API - product feeds for Shopping ads (replaces Content API for Shopping)

## 3. shared ideas

every API uses the same three things:

- a Google Cloud project - the API must be enabled in it
- OAuth 2.0 - gives a short lived access token (about 1 hour) and a long lived refresh token
- scopes - what the token may do

common scopes
- `https://www.googleapis.com/auth/adwords` - Google Ads API
- `https://www.googleapis.com/auth/analytics.readonly` - GA4 reports
- `https://www.googleapis.com/auth/webmasters.readonly` - Search Console

two ways to log in
- user flow - a person clicks "allow", you store the refresh token
- service account - a robot account, good for servers. Works well with GA4. For Google Ads the service account email must be added as a user of the ads account

## 4. Google Ads API

### 4.1 what it is

- the programmatic version of the Google Ads UI
- gRPC first, with a REST mapping (JSON over HTTPS)
- base url: `https://googleads.googleapis.com/v26/`
- current version: v26, latest minor v26.2 (2026-11-11)
- from v26 Google ships a release about every two weeks, so pin the major version and read the release notes often

### 4.2 the account tree

```
manager account (MCC)
  customer (the ads account, 10 digit id)
    campaign budget
    campaign          - goal, channel, budget, bidding
      ad group        - a theme
        ad            - what people see
        criteria      - keywords, audiences, placements
    conversion action - what counts as a result
```

- ids are written without dashes: `1234567890`
- every object has a resource name: `customers/1234567890/campaigns/555`

### 4.3 what you need before the first call

- a manager account - the developer token lives there (API Center)
- a developer token - identifies your app, sent on every call
- OAuth client id and secret from the Cloud project
- a refresh token for a user who can see the ads account

headers on every call
- `Authorization: Bearer ACCESS_TOKEN`
- `developer-token: DEV_TOKEN`
- `login-customer-id: MANAGER_ID` - only when you go through a manager account

access levels of the developer token
- test access - test accounts only
- explorer / basic / standard - production, with rising daily limits
- ⚠️ unknown: exact daily operation limits per level today, check the access levels page

### 4.4 reading - GAQL

All reading goes through one endpoint and one query language (GAQL). It looks like SQL.

```
SELECT campaign.name, metrics.clicks, metrics.cost_micros
FROM campaign
WHERE segments.date DURING LAST_30_DAYS
ORDER BY metrics.clicks DESC
```

- `FROM` picks the resource (campaign, ad_group, keyword_view, search_term_view ...)
- `metrics.*` are numbers, `segments.*` split the numbers (date, device, network)
- endpoints: `googleAds:search` (paged) and `googleAds:searchStream` (one stream)

### 4.5 writing - mutate

- each resource has a `:mutate` endpoint, for example `campaigns:mutate`
- a request holds a list of operations: `create`, `update` (with `updateMask`), `remove`
- `validateOnly: true` checks a request without changing anything
- `partialFailure: true` lets good operations pass when others fail

### 4.6 other useful services

- Keyword Planner - `generateKeywordIdeas`, search volume and competition per keyword
- conversion upload - offline conversions and enhanced conversions
- audiences - customer match lists (moving to the Data Manager API)
- recommendations - Google's suggestions, can be applied by API
- reach planner - forecasts for video and display

### 4.7 things that surprise people

- money is in micros: 1 unit of currency = 1,000,000 micros
- 64 bit numbers arrive as JSON strings: `"clicks": "42"`
- REST uses camelCase (`costMicros`), GAQL uses snake_case (`cost_micros`)
- new campaigns must declare `containsEuPoliticalAdvertising`
- create campaigns as `PAUSED`, enable after review
- old versions are switched off about a year after release

## 5. Google Analytics Data API (GA4)

- answers "what happened after the click"
- base url: `https://analyticsdata.googleapis.com/v1beta/`
- one main call: `properties/{propertyId}:runReport`
- no developer token, only OAuth

a report is three lists
- dimensions - how to group (`date`, `sessionSource`, `sessionCampaignName`, `country`)
- metrics - what to count (`sessions`, `activeUsers`, `keyEvents`, `totalRevenue`)
- date ranges - `startDate`, `endDate` (also `30daysAgo`, `today`)

other calls
- `runRealtimeReport` - last 30 minutes
- `batchRunReports` - several reports in one call
- `getMetadata` - list of valid dimensions and metrics

limits
- token based quota per property (per day, per hour, concurrent)
- add `"returnPropertyQuota": true` to see what is left

## 6. competitor research on Google

- Keyword Planner (Google Ads API) - demand and competition level per keyword
- auction insights - who you compete with in auctions. ⚠️ API access is allowlist only
- Ads Transparency Center - public site with every advertiser's ads. ⚠️ unknown: no official API found
- Search Console API - only your own site, good as a baseline

## 7. reading order

1. OAuth 2.0 basics - get a refresh token
2. GA4 `runReport` - easiest first success, no developer token
3. Google Ads account tree and GAQL - read only
4. Google Ads mutate - with `validateOnly` and a test account
5. conversions and audiences

## 8. sources

- https://developers.google.com/google-ads/api/docs/release-notes
- https://developers.google.com/ads/blog/posts/2026/10/announcing-v26-of-google-ads-api
- https://developers.google.com/google-ads/api/rest/auth
- https://developers.google.com/google-ads/api/rest/common/search
- https://developers.google.com/google-ads/api/docs/concepts/call-structure
- https://developers.google.com/google-ads/api/docs/deprecations
- https://developers.google.com/analytics/devguides/reporting/data/v1
