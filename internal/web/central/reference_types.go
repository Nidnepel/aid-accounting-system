package central

import "github.com/Nidnepel/aid-accounting-system/internal/reference"

type CategoryListPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Rows                 []reference.Category
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type CategoryFormData struct {
	Title                string
	Heading              string
	Intro                string
	Error                string
	CategoryID           int64
	Name                 string
	UnitOfMeasure        string
	FormAction           string
	SubmitLabel          string
	UnitInputVisible     bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type HeadquartersListPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Rows                 []reference.Headquarters
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type HeadquartersFormData struct {
	Title                string
	Heading              string
	Intro                string
	Error                string
	HeadquartersID       int64
	Name                 string
	Code                 string
	KindLabel            string
	FormAction           string
	SubmitLabel          string
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}
