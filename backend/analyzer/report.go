package analyzer

import "time"

type Severity string

const (
	SevCritical Severity = "CRITICAL"
	SevHigh     Severity = "HIGH"
	SevMedium   Severity = "MEDIUM"
	SevLow      Severity = "LOW"
	SevInfo     Severity = "INFO"
)

type Finding struct {
	Severity    Severity `json:"severity"`
	Category    string   `json:"category"`
	Title       string   `json:"title"`
	Evidence    string   `json:"evidence,omitempty"`
	Location    string   `json:"location,omitempty"` // line:col
	Confidence  string   `json:"confidence"`         // HIGH/MEDIUM/LOW
	Impact      string   `json:"impact,omitempty"`
	HowToVerify string   `json:"how_to_verify,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

type Summary struct {
	Score    int `json:"score"`
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Info     int `json:"info"`
	Total    int `json:"total"`
}

type Extracted struct {
	URLs             []string `json:"urls,omitempty"`
	Hosts            []string `json:"hosts,omitempty"`
	WebSockets       []string `json:"websockets,omitempty"`
	Endpoints        []string `json:"endpoints,omitempty"`
	GraphQLEndpoints []string `json:"graphql_endpoints,omitempty"`

	EndpointBuckets map[string][]string `json:"endpoint_buckets,omitempty"`
	QueryParameters []string            `json:"query_parameters,omitempty"`
	ParamRiskHints  map[string][]string `json:"param_risk_hints,omitempty"`

	LibraryFingerprints []string `json:"library_fingerprints,omitempty"`
	LibraryVersions     []string `json:"library_versions,omitempty"`
	SecurityHeaderNotes []string `json:"security_header_notes,omitempty"`

	SourceMap struct {
		Referenced []string `json:"referenced,omitempty"`
		Probed     []string `json:"probed,omitempty"`
		Downloaded []string `json:"downloaded,omitempty"`
		Sources    []string `json:"sources,omitempty"`
	} `json:"sourcemap,omitempty"`

	AssetGraph struct {
		AssetsDiscovered []string `json:"assets_discovered,omitempty"`
		AssetsFetched    []string `json:"assets_fetched,omitempty"`
		Depth            int      `json:"depth"`
		MaxAssets        int      `json:"max_assets"`
	} `json:"asset_graph,omitempty"`

	Cognito struct {
		Regions         []string `json:"regions,omitempty"`
		UserPoolIDs     []string `json:"user_pool_ids,omitempty"`
		IdentityPoolIDs []string `json:"identity_pool_ids,omitempty"`
		AppClientIDs    []string `json:"app_client_ids,omitempty"`
		AuthFlows       []string `json:"auth_flows,omitempty"`
		IDPEndpoints    []string `json:"idp_endpoints,omitempty"`

		SafeCommands []string `json:"safe_commands,omitempty"` // copy/paste helper commands
	} `json:"cognito,omitempty"`

	CloudRefs []string `json:"cloud_refs,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

type FileReport struct {
	Source      string    `json:"source"`
	Name        string    `json:"name"`
	FetchedURL  string    `json:"fetched_url,omitempty"`
	FetchStatus int       `json:"fetch_status,omitempty"`
	SizeBytes   int       `json:"size_bytes"`
	SHA256      string    `json:"sha256"`
	AnalyzedAt  time.Time `json:"analyzed_at"`

	MinifiedLikely bool   `json:"minified_likely"`
	EntropyHint    string `json:"entropy_hint,omitempty"`

	ChecksRun []string  `json:"checks_run"`
	Summary   Summary   `json:"summary"`
	Findings  []Finding `json:"findings"`
	Extracted Extracted `json:"extracted_data"`
}
