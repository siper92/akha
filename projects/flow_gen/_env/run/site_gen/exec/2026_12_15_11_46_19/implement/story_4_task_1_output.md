I created `internal/markdown/parse.go`. Nothing else was changed, and I did not run the build, since commands can't be run here.

**Files**

- **Created `internal/markdown/parse.go`**: the block parser for the Markdown subset.
  - `Line`, `Block`, and `Item` types with the fields from the task.
  - `Parse(lines []Line) []Block` is a line state machine. Blank lines end the current paragraph or list. `## ` and `### ` lines become headings. `- ` lines are collected into one list block. `![alt](src)` lines become image blocks. Other text joins the open paragraph with single spaces.
  - `headingLevel`, `listItem`, and `imageLine` are the helpers. Each one returns `ok` as false when its pattern does not match.

**Choices the task left open**

- Each line is trimmed of surrounding whitespace before it is classified, so indented list items and headings still match.
- A non-list text line after a list starts a new paragraph, and the list ends.
- A list line after a paragraph with no blank line ends the paragraph.
- `imageLine` accepts an empty alt text and leaves the check to the content layer, which requires non-empty alt text.
- Inline formatting, escaping, and link checks are not handled here. They belong to the inline renderer task.