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
		Title:   "Рабочая область регионального штаба",
		Heading: "Рабочая область регионального штаба",
		Intro:   "Региональный администратор работает только в пределах назначенного штаба: с остатками, входящими отправками, выдачей, порогами и запросами пополнения.",
		Nav: []NavItem{
			{Label: "Остатки регионального штаба", Href: "/regional/stock"},
			{Label: "Входящие отправки", Href: "/regional/shipments"},
			{Label: "Выдача помощи", Href: "/regional/distributions/new"},
			{Label: "Пороговые остатки", Href: "/regional/thresholds"},
			{Label: "Запрос пополнения", Href: "/regional/replenishment"},
		},
	}
}
