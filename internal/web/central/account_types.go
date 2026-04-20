package central

type AccountListPageData struct {
	Title                string
	Heading              string
	Intro                string
	Success              string
	Rows                 []AccountRowData
	HasRows              bool
	WorkspaceHomeLabel   string
	WorkspaceHomeHref    string
	WorkspaceHomeCurrent bool
	LogoutVisible        bool
}

type AccountRowData struct {
	ID              int64
	Login           string
	RoleLabel       string
	Headquarters    string
	VKPeerID        string
	StatusLabel     string
	StatusClassName string
}

type RegionalHeadquartersOption struct {
	ID       int64
	Name     string
	Selected bool
}

type AccountFormData struct {
	Title                        string
	Heading                      string
	Intro                        string
	Error                        string
	FormAction                   string
	SubmitLabel                  string
	Login                        string
	Password                     string
	PasswordLabel                string
	PasswordHint                 string
	VKPeerID                     string
	RoleLabel                    string
	HeadquartersLabel            string
	RegionalHeadquartersVisible  bool
	RegionalHeadquarters         []RegionalHeadquartersOption
	SelectedRegionalHeadquarters int64
	Blocked                      bool
	BlockedMessage               string
	IsEdit                       bool
	IsActive                     bool
	CanDeactivate                bool
	SoftDisableHint              string
	WorkspaceHomeLabel           string
	WorkspaceHomeHref            string
	WorkspaceHomeCurrent         bool
	LogoutVisible                bool
}
