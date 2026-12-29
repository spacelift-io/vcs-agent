package allowlist

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/spacelift-io/vcs-agent/privatevcs/validation"
)

// ErrNoMatch is returned when the request didn't match any planned API usage.
var ErrNoMatch = fmt.Errorf("vcs-agent: no match for request")

var vendorMatchers = map[validation.Vendor]func(r *http.Request) (name string, project string, err error){
	validation.AzureDevOps:         matchAzureDevOpsRequest,
	validation.BitbucketDatacenter: matchBitbucketDatacenterRequest,
	validation.GitHubEnterprise:    matchGitHubEnterpriseRequest,
	validation.GitLab:              matchGitLabRequest,
}

// MatchRequest matches the request based on the VCS vendor.
// It returns the API usage human-friendly name, as well as the target project.
// If the request isn't scope to a project (i.e. listing projects) it returns an empty string.
func MatchRequest(vendor validation.Vendor, r *http.Request) (name string, project string, err error) {
	// Patterns match the path as it was sent, so refuse one that resolves to something else.
	// A segment can carry parameters after a semicolon, which are not part of its name.
	for _, segment := range strings.Split(r.URL.Path, "/") {
		segment, _, _ = strings.Cut(segment, ";")
		if segment == "." || segment == ".." {
			return "", "", ErrNoMatch
		}
	}

	return vendorMatchers[vendor](r)
}
