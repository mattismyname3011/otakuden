// Package views holds the HTML pages, written as templ components.
// After changing a .templ file, run `templ generate` (or `make generate`).
package views

// The structs below are the data each page needs. Handlers fill them in.

type Category struct {
	Name string
	Slug string
}

type PostCard struct {
	Title    string
	Slug     string
	Summary  string
	CoverURL string
	Category string
	Date     string
	ReadMin  int
}

type HomePage struct {
	Latest     []PostCard
	Subscribed bool
}

type PostsPage struct {
	Posts      []PostCard
	Categories []Category
	ActiveCat  string
	Query      string
	Page       int
	TotalPages int
}

type PostPage struct {
	PostCard
	BodyHTML string
	Score    *int16
	Related  []PostCard
}

// ----- Admin -----

type AdminPostRow struct {
	ID       int64
	Title    string
	Slug     string
	Category string
	Status   string // Published, Scheduled or Draft
	Date     string
}

type Dashboard struct {
	Published, Scheduled, Drafts int64
	Subscribers                  int64
	VisitorsWeek                 int64
	Posts                        []AdminPostRow
}

type Editor struct {
	ID         int64 // 0 for a new post
	Title      string
	Slug       string
	Summary    string
	Body       string
	BodyHTML   string
	CoverURL   string
	CategoryID int64
	Featured   bool
	Score      string
	PublishAt  string // "2006-01-02T15:04", for the date input
	Status     string
	Categories []EditorCategory
	Error      string
	Saved      bool
}

type EditorCategory struct {
	ID   int64
	Name string
}

type KPI struct {
	Label  string
	Value  string
	Change string // e.g. "+12%" or "—"
	Up     bool
	Note   string
}

type Bar struct {
	Label     string
	ShowLabel bool
	Visitors  int64
	Views     int64
	// Positions in the SVG chart (0–1000 wide, 0–240 tall).
	X, W, VisitorsY, VisitorsH, ViewsY, ViewsH string
}

type ShareRow struct {
	Label   string
	Count   int64
	Percent int
}

type Stats struct {
	Range    string
	Ranges   []string
	Live     int64
	KPIs     []KPI
	Bars     []Bar
	TopPosts []ShareRow
	Sources  []ShareRow
	Devices  []ShareRow
	HasData  bool
}

type SubscriberRow struct {
	Email string
	Date  string
}

type CategoryRow struct {
	ID    int64
	Name  string
	Slug  string
	Posts int64
}

type CategoriesPage struct {
	Rows             []CategoryRow
	NewName, NewSlug string // kept when adding fails
	Error            string
	Notice           string
}

type SocialRow struct {
	ID   int64
	Name string
	URL  string
}

type SocialPage struct {
	Rows            []SocialRow
	NewName, NewURL string // kept when adding fails
	Error           string
	Notice          string
}

type SettingsPage struct {
	HeroTitle    string
	HeroText     string
	FooterText   string
	ContactEmail string
	SiteError    string
	SiteNotice   string

	HeroImageFront string
	HeroImageBack  string
	HeroTextColor  string
	ImagesError    string
	ImagesNotice   string

	AdminEmail    string
	AccountError  string
	AccountNotice string
}
