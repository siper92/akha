package view

import "html/template"

type base struct {
	Title     string
	Run       string
	Context   string
	Query     string
	FilterKey string
	Menu      []menuItem
}

type menuItem struct {
	Name   string
	URL    string
	Count  string
	Active bool
	Subs   []menuSub
}

type menuSub struct {
	ID     string
	Note   string
	URL    string
	Active bool
}

type stepRow struct {
	Name        string
	URL         string
	Status      string
	StatusClass string
	Meta        string
	Active      bool
	Children    []childRow
}

type childRow struct {
	Label  string
	Note   string
	URL    string
	Active bool
}

type linkItem struct {
	Label  string
	URL    string
	Active bool
}

type versionOption struct {
	Label    string
	Value    string
	Selected bool
}

type docView struct {
	Title          string
	Path           string
	Message        string
	EditURL        string
	Version        int
	HTML           template.HTML
	Tabs           []linkItem
	VersionOptions []versionOption
}

type outlineItem struct {
	Level  int
	Title  string
	Anchor string
}

type card struct {
	Title       string
	URL         string
	Status      string
	StatusClass string
	Meta        string
	Body        string
	Story       bool
}

type cardsView struct {
	Show    bool
	Filters []linkItem
	Items   []card
}

type homePage struct {
	base
	Steps        []stepRow
	Doc          docView
	Cards        cardsView
	Outline      []outlineItem
	OutlineTitle string
}

type searchResult struct {
	Title string
	Path  string
	Meta  string
	URL   string
}

type searchPage struct {
	base
	Searched bool
	Results  []searchResult
}

type editPage struct {
	base
	Heading   string
	Path      string
	KeyValue  string
	Content   string
	CancelURL string
	Error     string
	Version   int
}

type errorPage struct {
	base
	Code    int
	Message string
}
