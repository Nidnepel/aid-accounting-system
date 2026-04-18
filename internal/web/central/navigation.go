package central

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
		Title:   "Central workspace",
		Heading: "Central workspace",
		Intro:   "Central admins work only with central inventory, dispatch preparation, and shared reference data.",
		Nav: []NavItem{
			{Label: "Central stock", Href: "/central/stock"},
			{Label: "Central intake", Href: "/central/intake"},
			{Label: "Shipments", Href: "/central/shipments"},
			{Label: "Category reference", Href: "/central/reference/categories"},
			{Label: "Headquarters reference", Href: "/central/reference/headquarters"},
		},
	}
}
