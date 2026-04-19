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
		Title:   "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ",
		Heading: "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ",
		Intro:   "",
		Nav: []NavItem{
			{Label: "Остатки регионального штаба", Href: "/regional/stock"},
			{Label: "Входящие поставки", Href: "/regional/shipments"},
			{Label: "Выдача помощи", Href: "/regional/distributions/new"},
			{Label: "Пороговые остатки", Href: "/regional/thresholds"},
			{Label: "Запрос пополнения", Href: "/regional/replenishment"},
		},
	}
}
