I wrote `internal/site/pages.go` with the five page view models and their constructors. I could not compile it because commands can't be run here, so `go build` and `go vet` still need to be run.

**Files changed**

- **`internal/site/pages.go`** (created): Defines the `PageBase` struct and the `HomeData`, `CitiesData`, `CityData`, `AboutData`, and `NotFoundData` structs, each embedding `PageBase`. It also adds `newPageBase`, `NewHomeData`, `NewCitiesData`, `NewCityData`, `NewAboutData`, and `NewNotFoundData`. It uses the existing `Routes`, `mainNav`, `cityLinks`, `featuredLinks`, `groupByCountry`, `neighborsOf`, and `sectionLinks` helpers. Nothing else was changed.

**Choices the spec left open**

- Home and about titles come from the page front matter (`title`), and their descriptions come from `summary`.
- The cities index title is "Cities", and the not-found title is "Page not found".
- Breadcrumbs include a URL on every item, including the last one, so the template decides how to mark the current page.
- City pages mark "Cities" as the active nav item. The not-found page has no active nav item.