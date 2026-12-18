I created `internal/site/navigation.go`. It is the only file I changed. I read `routes.go` and `content/model.go` first and matched their names and types. I could not compile it, because commands can't be run here.

The file contains:

- **Types:** `NavItem`, `Crumb`, `CityLink`, `CountryGroup`, `Neighbors` (pointer fields, nil at the ends), and `SectionLink`.
- **`mainNav`:** returns Home, Cities, and About with `Active` set from the key.
- **`cityLinks`:** converts cities to links in the order given and builds each URL with `routes.City`.
- **`groupByCountry`:** groups by country, with countries and cities sorted by name. It works on a copy, so the input is not changed.
- **`neighborsOf`:** finds the city by slug in name order and returns the previous and next link with no wrap-around. An unknown slug returns empty neighbors.
- **`sectionLinks`:** returns one link per section in the order the city has them.
- **`featuredLinks`:** returns the featured cities sorted by name, or the first three by name when none are featured.

Decisions beyond the task text:

- `neighborsOf` sorts its own copy by name, so the result does not depend on the order it receives. The loader already sorts, so this only adds safety.
- The main nav labels are "Home", "Cities", and "About". The task did not give label text.
- The helper `sortLinksByName` and the constant `fallbackFeaturedCount` are unexported additions in the same package.

I did not write `navigation_test.go`, because this task covers only `navigation.go`.