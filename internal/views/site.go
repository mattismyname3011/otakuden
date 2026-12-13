package views

import "context"

// Site holds the texts and links that admins change on the Settings and
// Social links pages. Every page gets it through the request context, so
// handlers don't have to pass it around.
type Site struct {
	HeroTitle    string
	HeroText     string
	FooterText   string
	ContactEmail string
	// Pictures for the two home page cards; empty shows the built-in design.
	HeroImageFront string
	HeroImageBack  string
	// Colour of the welcome text on the front card; empty = automatic.
	HeroTextColor string
	Social        []SocialLink
}

type SocialLink struct {
	Name string
	URL  string
}

type siteKey struct{}

// WithSite stores the site info in the context, for the templates to read.
func WithSite(ctx context.Context, s Site) context.Context {
	return context.WithValue(ctx, siteKey{}, s)
}

// siteOf returns the site info, or sensible defaults if it is missing.
func siteOf(ctx context.Context) Site {
	if s, ok := ctx.Value(siteKey{}).(Site); ok {
		return s
	}
	return DefaultSite
}

// DefaultSite is used if the settings can't be loaded from the database.
var DefaultSite = Site{
	HeroTitle:  "Your cozy corner of the otaku world.",
	HeroText:   "Reviews, recommendations, hauls and hot takes for people who never really stop thinking about their favourite series. Pull up a beanbag and stay a while.",
	FooterText: "© My Otaku Den. Made by fans, for fans.",
}

// followHref is where "Follow us" buttons go: the social links on the home
// page, or the newsletter sign-up if there are no links.
func followHref(ctx context.Context) string {
	if len(siteOf(ctx).Social) > 0 {
		return "/#follow"
	}
	return "/#community"
}

// CSSVersion is added to the stylesheet link (app.css?v=…) so browsers load
// the new file as soon as it changes, instead of a cached copy. Set at startup.
var CSSVersion = "1"

// ThemeCSS is the small stylesheet with the colours chosen in Settings. It is
// a separate file because the site's security policy blocks inline styles.
// The colour is checked to be #rrggbb when saved.
func ThemeCSS(s Site) string {
	if s.HeroTextColor == "" {
		return ""
	}
	return ".welcome-card{color:" + s.HeroTextColor + "}\n"
}
