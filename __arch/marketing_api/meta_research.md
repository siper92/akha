# Meta marketing and ads APIs - research

checked on 2026-12-04
examples: [meta_examples.md](meta_examples.md)

## 1. the big picture

Meta has one base API - the Graph API. Everything else is a part of it.

- Graph API - the base: objects, connections, fields
- Marketing API - the ads part of the Graph API (Facebook, Instagram, Messenger, Audience Network)
- the other marketing APIs reuse the same url, token and versioning

Learn the Graph API shape once and every Meta API looks familiar.

## 2. the Graph API shape

- base url: `https://graph.facebook.com/v26.0/`
- current version: v26.0 (released 2026-07-29), Graph API and Marketing API share version numbers
- a version lives about two years, Marketing API versions are retired sooner

three ideas
- node - an object with an id (`/123456`)
- edge - a list hanging off a node (`/123456/campaigns`)
- fields - you get only what you ask for (`?fields=name,status`)

verbs
- `GET` reads, `POST` creates and updates, `DELETE` removes
- lists are paged: follow `paging.next` until it is missing

errors come as one object
- `error.code`, `error.error_subcode`, `error.message`, `error.fbtrace_id`

## 3. the API family

paid ads
- Marketing API - campaigns, ad sets, ads, creatives, audiences
- Insights API - ad performance reports (an edge of the Marketing API)
- Conversions API - send web, app and offline events from your server
- Catalog API - product feeds for shopping and dynamic ads

research
- Ad Library API - public archive of ads (`ads_archive`)

organic
- Pages API - posts, comments, page insights
- Instagram API - media, comments, account insights
- Threads API - posts and insights

messaging
- WhatsApp Business Platform (Cloud API) - templates, marketing messages
- Messenger Platform - chat with customers

## 4. access

what you need
- a Meta developer account and an app
- a business portfolio (Business Manager) that owns the ad account
- an access token with the right permissions

permissions
- `ads_read` - read ads and insights
- `ads_management` - create and change ads
- `business_management` - manage business assets
- `pages_read_engagement`, `instagram_basic` - organic data

token types
- user token - short lived (hours), can be swapped for a long lived one (about 60 days)
- system user token - a robot user inside the business, best for servers, can be set to never expire
- page token - acts as a page

access levels
- standard access - works on your own assets, enough to start
- advanced access - needed for other people's ad accounts, requires app review and business verification

## 5. Marketing API

### 5.1 the account tree

```
business portfolio
  ad account (act_<id>)
    campaign    - objective
      ad set    - audience, placement, schedule, budget, bid
        ad      - links an ad set to a creative
    ad creative - image or video, text, link
    custom audience
  pixel / dataset - receives conversion events
  page, instagram account - the identity an ad runs under
```

- ad account ids always carry the prefix `act_`
- budget sits on the campaign (Advantage campaign budget) or on each ad set

### 5.2 creating ads - four steps

1. campaign - `POST /act_<id>/campaigns` with `objective`
2. ad set - `POST /act_<id>/adsets` with `targeting`, `optimization_goal`, `billing_event`
3. creative - `POST /act_<id>/adcreatives` with `object_story_spec`
4. ad - `POST /act_<id>/ads` with `adset_id` and `creative`

objectives (the `OUTCOME_` family)
- `OUTCOME_AWARENESS`, `OUTCOME_TRAFFIC`, `OUTCOME_ENGAGEMENT`
- `OUTCOME_LEADS`, `OUTCOME_APP_PROMOTION`, `OUTCOME_SALES`

### 5.3 reading results - Insights

- `GET /<object_id>/insights` on an ad account, campaign, ad set or ad
- `level` - at which depth to group: `account`, `campaign`, `adset`, `ad`
- `fields` - `impressions`, `clicks`, `spend`, `ctr`, `cpc`, `actions`
- `date_preset` (`last_30d`) or `time_range` (`{"since":"...","until":"..."}`)
- `breakdowns` - split by `age`, `gender`, `country`, `publisher_platform`
- `time_increment=1` - one row per day
- big reports: `POST` to the same edge starts an async job, poll it, then read the result

### 5.4 audiences

- custom audience - your own customers (hashed emails or phones, site visitors)
- lookalike audience - people similar to a custom audience
- Advantage+ audience - Meta picks the audience, your targeting is a hint

### 5.5 things that surprise people

- budgets are in the smallest currency unit: `1000` = 10.00 USD
- numbers in insights arrive as strings: `"spend": "12.34"`
- `special_ad_categories` is required on every campaign, send `[]` when none apply
- create everything as `PAUSED`, enable after review
- list parameters are JSON inside the query string: `ad_reached_countries=["DE"]`
- ⚠️ unknown: exact required fields change between versions, check the changelog for v26.0 before a first create call

## 6. Conversions API

- your server tells Meta what happened: purchase, lead, sign up
- `POST /<pixel_id>/events`
- each event has `event_name`, `event_time`, `action_source`, `user_data`
- personal data (`em`, `ph`) must be SHA-256 hashed, lower case and trimmed first
- send `event_id` on both the browser pixel and the server so Meta can remove duplicates
- better events lead to better ad delivery, this is why it belongs in the marketing set

## 7. Ad Library API - competitor research

- public archive of ads on Meta platforms
- `GET /ads_archive`
- main parameters: `search_terms` or `search_page_ids` (up to 10), `ad_reached_countries`, `ad_type`, `ad_active_status`
- useful fields: `page_name`, `ad_creative_bodies`, `ad_delivery_start_time`, `ad_snapshot_url`, `publisher_platforms`

coverage
- political and issue ads - all countries, kept for years, with spend and impression ranges
- all other ads - only ads delivered to the EU and UK

access
- needs a developer app and a token
- ⚠️ unknown: sources disagree on identity confirmation and app review, check the official ads_archive page
- ⚠️ terms limit reuse of the data, read them before storing or reselling

## 8. limits

- limits are a moving score, not a fixed number
- Marketing API uses business use case limits per ad account
- read the response header `X-Business-Use-Case-Usage` to see how close you are
- error codes `4`, `17`, `613` and `80000` to `80014` mean slow down
- advanced access raises the limits

## 9. reading order

1. Graph API basics - node, edge, fields, paging
2. tokens and permissions - get a system user token
3. Insights - read only, safe first success
4. Ad Library - competitor data
5. campaign, ad set, creative, ad - in a paused state
6. Conversions API

## 10. sources

- https://developers.facebook.com/docs/graph-api/changelog/version26.0
- https://developers.facebook.com/blog/post/2026/07/29/introducing-graph-api-v26-and-marketing-api-v26/
- https://developers.facebook.com/docs/marketing-api/marketing-api-changelog
- https://developers.facebook.com/docs/graph-api/reference/ads_archive/
- https://developers.facebook.com/docs/marketing-api
