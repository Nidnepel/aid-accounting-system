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
		Title:   "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ",
		Heading: "СИСТЕМА УЧЕТА ГУМАНИТАРНОЙ ПОМОЩИ",
		Intro:   "",
		Nav: []NavItem{
			{Label: "Остатки центрального штаба", Href: "/central/stock"},
			{Label: "Приемка центрального штаба", Href: "/central/intake"},
			{Label: "Поставки", Href: "/central/shipments"},
			{Label: "Справочник категорий", Href: "/central/reference/categories"},
			{Label: "Справочник штабов", Href: "/central/reference/headquarters"},
			{Label: "Управление аккаунтами", Href: "/central/accounts"},
		},
	}
}
