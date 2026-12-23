package tools

const (
	websiteBaseUrl          = "https://quollix.org"
	UsageDocsBaseUrl        = websiteBaseUrl + "/docs/usage"
	InstalledAppDocsBaseUrl = UsageDocsBaseUrl + "/installed-apps"
)

var OfficialAppNames = []string{
	"forgejo",
	"hedgedoc",
	"jitsi",
	"nextcloud",
	"vaultwarden",
	"wikijs",
	"wordpress",
	"zulip",
}

type UsageDocsLinksType struct {
	Settings      string
	InstalledApps string
	Users         string
	AppStore      string
	StoreVersions string
	Extensions    string
	Redirects     string
	AppDomains    string
	AppSecrets    string
	Backups       string
	AppSso        string
	Federation    string
	OidcProviders string
	OidcClients   string
	Maintenance   string
	Email         string
	Terminal      string
	Groups        string
	Alerts        string
}

type LinksType struct {
	Website            string
	GitHubRepositories string
	FeedbackDocs       string
	UsageDocs          UsageDocsLinksType
}

func InstalledAppDocsUrl(appName string) string {
	return InstalledAppDocsBaseUrl + "/" + appName
}

var Links = LinksType{
	Website:            websiteBaseUrl,
	GitHubRepositories: "https://github.com/orgs/quollix/repositories",
	FeedbackDocs:       websiteBaseUrl + "/docs/resources/feedback/",
	UsageDocs: UsageDocsLinksType{
		Settings:      UsageDocsBaseUrl + "/settings",
		InstalledApps: UsageDocsBaseUrl + "/installed-apps",
		Users:         UsageDocsBaseUrl + "/users",
		AppStore:      UsageDocsBaseUrl + "/app-store",
		StoreVersions: UsageDocsBaseUrl + "/app-store",
		Extensions:    UsageDocsBaseUrl + "/extensions",
		Redirects:     UsageDocsBaseUrl + "/redirects",
		AppDomains:    UsageDocsBaseUrl + "/app-domains",
		AppSecrets:    UsageDocsBaseUrl + "/app-secrets",
		Backups:       UsageDocsBaseUrl + "/backups",
		AppSso:        UsageDocsBaseUrl + "/app-sso",
		Federation:    UsageDocsBaseUrl + "/federation",
		OidcProviders: UsageDocsBaseUrl + "/federation/oidc-providers",
		OidcClients:   UsageDocsBaseUrl + "/federation/oidc-clients",
		Maintenance:   UsageDocsBaseUrl + "/maintenance",
		Email:         UsageDocsBaseUrl + "/email",
		Terminal:      UsageDocsBaseUrl + "/terminal",
		Groups:        UsageDocsBaseUrl + "/groups",
		Alerts:        UsageDocsBaseUrl + "/alerts",
	},
}
