package frontend

import (
	"server/alerts"

	api "github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
)

type AppSsoPageContent struct {
	Apps []api.AdminAppDto
}

type RedirectsPageContent struct {
	Redirects []api.RedirectDto
}

type AppDomainsPageContent struct {
	AppDomains []api.AppDomainDto
	Containers []string
}

type ProvidersPageContent struct {
	AuthProviders []api.OidcAuthProviderDto
}

type OidcClientsPageContent struct {
	Clients []api.OidcRelyingPartyDto
}

type SignInPageContent struct {
	OidcAuthProviders []SignInOidcProviderDto
}

type SignInOidcProviderDto struct {
	Id   int
	Name string
}

type EmailPageContent struct {
	EmailConfig                *u.EmailConfig
	ExposeRealEmailInOidcToken bool
	InvitationEmailTemplate    string
	BroadcastEmailTemplate     string
}

type TerminalAppsPageContent struct {
	Apps []api.AdminAppDto
}

type TerminalServicesPageContent struct {
	Maintainer   string
	AppName      string
	ServiceNames []string
}

type TerminalViewPageContent struct {
	Maintainer  string
	AppName     string
	ServiceName string
}

type GroupDTO struct {
	Id   string
	Name string
}

type GroupsPageContent struct {
	Groups []GroupDTO
}

type MemberDto struct {
	Id   string
	Name string
}

type GroupMembersPageContent struct {
	In        []MemberDto
	NotIn     []MemberDto
	GroupId   string
	GroupName string
}

type GroupAppsPageContent struct {
	AccessGrantedApps    []string
	AccessNotGrantedApps []string
	GroupId              string
	GroupName            string
}

type SetPasswordPageContent struct {
	Username string
}

type BackupsPageContent struct {
	Maintainer string
	AppName    string
	IsLoading  bool
	Backups    []BackupsDto
}

type BackedUpAppsPageContent struct {
	IsBackupEnabled bool
	IsLoading       bool
	Apps            []api.MaintainerAndApp
}

type BackedUpAppsPageLoadResponse struct {
	IsRunning bool                   `json:"is_running"`
	Apps      []api.MaintainerAndApp `json:"apps"`
}

type BackupsPageLoadResponse struct {
	IsRunning bool         `json:"is_running"`
	Backups   []BackupsDto `json:"backups"`
}

type BackupsDto struct {
	BackupId                      string `json:"backup_id"`
	VersionName                   string `json:"version_name"`
	VersionCreationDate           string `json:"version_creation_date"`
	Description                   string `json:"description"`
	BackupCreationDate            string `json:"backup_creation_date"`
	CreatedWithApplicationVersion string `json:"created_with_application_version"`
}

type VersionsPageContent struct {
	Maintainer  string
	App         string
	IsInstalled bool
	Versions    []VersionDto
}

type VersionDto struct {
	VersionId                  int
	Name                       string
	CreationTimestampFormatted string
	IsMigrationCheckpoint      bool
	CanInstall                 bool
}

type StorePageContent struct {
	MaintainerSearchTerm string
	AppSearchTerm        string
	ShowUnofficialApps   bool
	Apps                 []StoreAppDto
}

type StoreAppDto struct {
	Maintainer                     string
	AppName                        string
	LatestVersionId                int
	LatestVersionName              string
	LatestVersionCreationTimestamp string
	CanInstall                     bool
}

type UsersPageContent struct {
	Users          []UserFrontendDto
	IsEmailEnabled bool
}

type UserFrontendDto struct {
	Id                             int
	Username                       string
	Email                          string
	IsAdmin                        bool
	IsEnabled                      bool
	SetPasswordLink                string
	SetPasswordTokenExpirationDate string
	CreatedAt                      string
}

type AppsPageContent struct {
	Apps            []InstalledAppPageDto
	IsBackupEnabled bool
}

type InstalledAppPageDto struct {
	AppId                             string
	Maintainer                        string
	AppName                           string
	VersionName                       string
	AccessPolicy                      string
	DocsUrl                           string
	VersionCreationTimestampFormatted string
	VersionCreationTimestampTooltip   string
	IsRunning                         bool
	IsOfficialDatabaseApp             bool
	IsOpenable                        bool
	IsOfficial                        bool
	IsPublic                          bool
}

type AppExtensionsPageContent struct {
	App     api.AdminAppDto
	Enabled map[string]bool
}

type AppsWithSecretsPageContent struct {
	Apps []api.AdminAppDto
}

type AppSecretPageContent struct {
	App     api.AdminAppDto
	Secrets []AppSecretRow
}

type AppSecretRow struct {
	Name  string
	Value string
	Used  bool
}

type MaintenanceWindowOption struct {
	Value int
	Label string
}

type SettingsPageContent struct {
	ObservabilitySettings    *api.ObservabilitySettings
	BackupServer             *api.BackupServerConfigs
	MaintenanceConfig        *api.MaintenanceConfig
	RetentionPolicy          *api.RetentionPolicy
	MaintenanceWindowOptions []MaintenanceWindowOption
	IanaTimezoneOptions      []string
	NextMaintenanceAt        string
}

type UserEditPage struct {
	UserId string
	User   *api.User
}

type MaintenancePage struct {
	Apps []api.AdminAppDto
}

type AlertsPage struct {
	Settings        *api.AlertSettings
	Alerts          []AlertRow
	HasFiringAlerts bool
}

type AlertRow struct {
	Id      string
	Name    string
	Enabled bool
	Status  string
}

func alertRow(id, name string, enabled bool, state alerts.AlertRuntimeState) AlertRow {
	status := string(state.Status)
	if !enabled {
		status = "unknown"
	}
	return AlertRow{
		Id:      id,
		Name:    name,
		Enabled: enabled,
		Status:  status,
	}
}

type AccountPageData struct {
	Username      string
	Email         string
	Role          string
	IsPasswordSet bool
}
