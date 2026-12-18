I created `internal/content/model.go`. It is the only file changed for this task. I could not compile it because commands cannot be run here.

**Created**

- `internal/content/model.go`: the content model for the `content` package.
  - Types: `Collection`, `City`, `Section`, `Block`, `Place`, `Fact`, `Image`, `Page`, `Category`, `SectionSpec`, and `ContentError`. Field names and types follow the task definition.
  - `ContentError.Error()` returns `file:line: message`, or `file: message` when the line is 0.
  - `Categories` lists sights, food, transport, and practical, with the labels Sights, Food, Transport, and Practical.
  - `SectionSpecs` lists the eight required sections in the fixed order. Each ID is the slug of its title, for example `why-visit` and `short-itineraries`.

The only import is `html/template`, which is needed for `Block.HTML`. The model does not depend on the `markdown` package.