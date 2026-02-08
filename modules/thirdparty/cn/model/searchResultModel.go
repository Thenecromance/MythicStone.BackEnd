package responseModel

type SearchResult struct {
	RoleName   string `json:"role_name"`
	RealmSlug  string `json:"realm_slug"`
	ServerName string `json:"server_name"`
	Level      int    `json:"level"`
	ClassId    int    `json:"class_id"`
	ClassName  string `json:"class_name"`
}
