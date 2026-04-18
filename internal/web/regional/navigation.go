package regional

type NavItem struct {
	Label string
	Href  string
}

type LandingPage struct {
	Title   string
	Heading string
	Intro   string
	Nav     []NavItem
}

func LandingPageData() LandingPage {
	return LandingPage{
		Title:   "Regional workspace",
		Heading: "Regional workspace",
		Intro:   "Regional admins stay inside their assigned headquarters for stock, reception, distribution, thresholds, and replenishment.",
		Nav: []NavItem{
			{Label: "Regional stock", Href: "/regional/stock"},
			{Label: "Inbound shipments", Href: "/regional/shipments"},
			{Label: "Distribution", Href: "/regional/distributions/new"},
			{Label: "Thresholds", Href: "/regional/thresholds"},
			{Label: "Replenishment request", Href: "/regional/replenishment"},
		},
	}
}
