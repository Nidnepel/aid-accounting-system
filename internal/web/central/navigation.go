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
		Title:   "Рабочая область центрального штаба",
		Heading: "Рабочая область центрального штаба",
		Intro:   "Центральный администратор работает только с остатками центрального штаба, приемкой помощи и общими справочниками.",
		Nav: []NavItem{
			{Label: "Остатки центрального штаба", Href: "/central/stock"},
			{Label: "Приемка центрального штаба", Href: "/central/intake"},
			{Label: "Отправки", Href: "/central/shipments"},
			{Label: "Справочник категорий", Href: "/central/reference/categories"},
			{Label: "Справочник штабов", Href: "/central/reference/headquarters"},
		},
	}
}
