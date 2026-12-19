package model

import "time"

type Repository struct {
	Key            string `json:"key"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	URL            string `json:"url"`
	PackageType    string `json:"packageType"`
	UpstreamRepoKey *string `json:"upstreamRepoKey"`
	Project        string `json:"project,omitempty"`
	FilesCount     int64  `json:"-"`
	UsedSpace      string `json:"-"`
	UsedBytes      int64  `json:"-"`
	Percentage     string `json:"-"`
	LastDeployed   string `json:"-"`
}

type StorageInfo struct {
	BinariesSummary         map[string]string `json:"binariesSummary"`
	FileStoreSummary        map[string]string `json:"fileStoreSummary"`
	RepositoriesSummaryList []RepoSummary     `json:"repositoriesSummaryList"`
}

type RepoSummary struct {
	RepoKey     string `json:"repoKey"`
	RepoType    string `json:"repoType"`
	FoldersCount int   `json:"foldersCount"`
	FilesCount  int64  `json:"filesCount"`
	UsedSpace   string `json:"usedSpace"`
	ItemsCount  int64  `json:"itemsCount"`
	PackageType string `json:"packageType"`
	Percentage  string `json:"percentage"`
}

type TreeItem struct {
	Repo       string
	Path       string
	Name       string
	Folder     bool
	Size       int64
	Modified   time.Time
	ModifiedBy string
	SHA256     string
	Downloads  int64
}

type FileInfo struct {
	URI          string            `json:"uri"`
	DownloadURI  string            `json:"downloadUri"`
	Repo         string            `json:"repo"`
	Path         string            `json:"path"`
	Created      string            `json:"created"`
	CreatedBy    string            `json:"createdBy"`
	LastModified string            `json:"lastModified"`
	ModifiedBy   string            `json:"modifiedBy"`
	LastUpdated  string            `json:"lastUpdated"`
	Size         string            `json:"size"`
	MimeType     string            `json:"mimeType"`
	Checksums    map[string]string `json:"checksums"`
	Children     []FolderChild     `json:"children"`
}

type FolderChild struct {
	URI    string `json:"uri"`
	Folder bool   `json:"folder"`
}

type ItemProperties struct {
	URI        string              `json:"uri"`
	Properties map[string][]string `json:"properties"`
}

type FileStats struct {
	URI              string `json:"uri"`
	DownloadCount    int64  `json:"downloadCount"`
	LastDownloaded   int64  `json:"lastDownloaded"`
	LastDownloadedBy string `json:"lastDownloadedBy"`
}

type AQLResult struct {
	Results []map[string]any `json:"results"`
	Range   AQLRange         `json:"range"`
}

type AQLRange struct {
	StartPos     int    `json:"start_pos"`
	EndPos       int    `json:"end_pos"`
	Total        int    `json:"total"`
	Limit        int    `json:"limit"`
	Notification string `json:"notification"`
}

type Version struct {
	Version  string   `json:"version"`
	Revision string   `json:"revision"`
	Addons   []string `json:"addons"`
	License  string   `json:"license"`
}

type XrayVersion struct {
	XrayVersion  string `json:"xray_version"`
	XrayRevision string `json:"xray_revision"`
}

type Health struct {
	Router   HealthNode   `json:"router"`
	Services []HealthNode `json:"services"`
}

type HealthNode struct {
	ServiceID string `json:"service_id"`
	NodeID    string `json:"node_id"`
	State     string `json:"state"`
	Message   string `json:"message"`
}

type BuildSummary struct {
	URI         string `json:"uri"`
	LastStarted string `json:"lastStarted"`
}

type AllBuilds struct {
	URI    string         `json:"uri"`
	Builds []BuildSummary `json:"builds"`
}

type BuildNumber struct {
	URI     string `json:"uri"`
	Started string `json:"started"`
}

type BuildRuns struct {
	URI           string        `json:"uri"`
	BuildsNumbers []BuildNumber `json:"buildsNumbers"`
}

type BuildInfoResponse struct {
	URI       string    `json:"uri"`
	BuildInfo BuildInfo `json:"buildInfo"`
}

type BuildInfo struct {
	Name              string        `json:"name"`
	Number            string        `json:"number"`
	Started           string        `json:"started"`
	BuildAgent        NamedVersion  `json:"buildAgent"`
	Agent             NamedVersion  `json:"agent"`
	ArtifactoryPrincipal string     `json:"artifactoryPrincipal"`
	VCS               []VCSInfo     `json:"vcs"`
	Modules           []BuildModule `json:"modules"`
	Statuses          []BuildStatus `json:"statuses"`
}

type NamedVersion struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type VCSInfo struct {
	Revision string `json:"revision"`
	Branch   string `json:"branch"`
	URL      string `json:"url"`
}

type BuildModule struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	Artifacts    []BuildArtifact `json:"artifacts"`
	Dependencies []BuildDep      `json:"dependencies"`
}

type BuildArtifact struct {
	Type string `json:"type"`
	SHA1 string `json:"sha1"`
	Name string `json:"name"`
	Path string `json:"path"`
}

type BuildDep struct {
	Type   string   `json:"type"`
	SHA1   string   `json:"sha1"`
	ID     string   `json:"id"`
	Scopes []string `json:"scopes"`
}

type BuildStatus struct {
	Status string `json:"status"`
}

type Violation struct {
	Description        string   `json:"description"`
	Severity           string   `json:"severity"`
	Type               string   `json:"type"`
	InfectedComponents []string `json:"infected_components"`
	Created            string   `json:"created"`
	WatchName          string   `json:"watch_name"`
	IssueID            string   `json:"issue_id"`
	ImpactedArtifacts  []string `json:"impacted_artifacts"`
	CVE                string   `json:"-"`
}

type ViolationsResponse struct {
	TotalViolations int         `json:"total_violations"`
	Violations      []Violation `json:"violations"`
}

type User struct {
	Username     string   `json:"username"`
	URI          string   `json:"uri"`
	Realm        string   `json:"realm"`
	Status       string   `json:"status"`
	Admin        bool     `json:"admin"`
	Groups       []string `json:"groups"`
	LastLoggedIn string   `json:"last_logged_in"`
	Email        string   `json:"email"`
}

type UserList struct {
	Users  []User `json:"users"`
	Cursor string `json:"cursor"`
}

type Group struct {
	Name string `json:"group_name"`
	URI  string `json:"uri"`
}

type GroupList struct {
	Groups []Group `json:"groups"`
	Cursor string  `json:"cursor"`
}

type PermissionRef struct {
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type PermissionList struct {
	Permissions []PermissionRef `json:"permissions"`
	Cursor      string          `json:"cursor"`
}

type Token struct {
	TokenID     string `json:"token_id"`
	Subject     string `json:"subject"`
	Expiry      *int64 `json:"expiry"`
	IssuedAt    int64  `json:"issued_at"`
	Issuer      string `json:"issuer"`
	Description string `json:"description"`
	Refreshable bool   `json:"refreshable"`
	Scope       string `json:"scope"`
	LastUsed    *int64 `json:"last_used"`
}

type TokenList struct {
	Tokens []Token `json:"tokens"`
}

type Project struct {
	ProjectKey        string `json:"project_key"`
	DisplayName       string `json:"display_name"`
	Description       string `json:"description"`
	StorageQuotaBytes int64  `json:"storage_quota_bytes"`
}

type Watch struct {
	Name        string `json:"general_data,omitempty"`
	WatchName   string `json:"name"`
	Description string `json:"description"`
}

type Policy struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type PlatformInfo struct {
	ArtifactoryVersion string
	XrayVersion        string
	XrayAvailable      bool
	User               string
	Admin              bool
	ProjectsAvailable  bool
}
