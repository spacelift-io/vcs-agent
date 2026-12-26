package allowlist

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/spacelift-io/vcs-agent/privatevcs/validation"
)

func TestMatchRequest(t *testing.T) {
	const bitbucketRepo = "/rest/api/1.0/projects/KEY/repos/infra"

	for _, tc := range []struct {
		vendor             validation.Vendor
		method, path       string
		wantName, wantRepo string
	}{
		{validation.GitLab, http.MethodGet, "/api/v4/personal_access_tokens/self", "Get Current Access Token", ""},
		{validation.GitLab, http.MethodGet, "/api/v4/namespaces/group%2Fsubgroup", "Get Namespace", ""},
		{validation.GitLab, http.MethodGet, "/api/v4/projects/group%2Finfra/repository/tags", "List Tags", "group%2Finfra"},
		{validation.GitLab, http.MethodGet, "/api/v4/projects/group%2Finfra/repository/tags/release%2Fv1.0", "Get Tag", "group%2Finfra"},
		{validation.GitLab, http.MethodGet, "/api/v4/projects/group%2Finfra/repository/commits/abc123/diff", "Get Commit Diff", "group%2Finfra"},
		{validation.GitLab, http.MethodGet, "/group/infra.git/info/refs", "Git Clone - info/refs", "group/infra"},
		{validation.GitLab, http.MethodGet, "/group/subgroup/infra.git/info/refs", "Git Clone - info/refs", "group/subgroup/infra"},
		{validation.GitLab, http.MethodPost, "/group/subgroup/infra.git/git-upload-pack", "Git Clone - git-upload-pack", "group/subgroup/infra"},
		{validation.GitLab, http.MethodGet, "/group/infra/../../other/repo.git/info/refs", "", ""},
		{validation.GitLab, http.MethodGet, "/group/infra%2F..%2F..%2Fother%2Frepo.git/info/refs", "", ""},
		{validation.GitLab, http.MethodGet, "/group/.infra.git/info/refs", "Git Clone - info/refs", "group/.infra"},
		{validation.GitLab, http.MethodPost, "/group/infra.git/git-receive-pack", "", ""},
		{validation.GitLab, http.MethodGet, "/api/v4/projects/group%2Finfra/repository/commits/v1.0", "Get Commit", "group%2Finfra"},

		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags", "List Tags", "KEY/infra"},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/v1.0", "Get Tag", "KEY/infra"},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/release/v1.0", "Get Tag", "KEY/infra"},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/%C3%A9t%C3%A9", "Get Tag", "KEY/infra"},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/../../other", "", ""},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/..;/..;/other", "", ""},
		{validation.BitbucketDatacenter, http.MethodGet, bitbucketRepo + "/tags/%2e%2e;x/%2e%2e;x/other", "", ""},
		{validation.BitbucketDatacenter, http.MethodGet, "/scm/KEY/infra.git/info/refs", "Git Clone - info/refs", "KEY/infra"},
		{validation.BitbucketDatacenter, http.MethodPost, "/scm/KEY/infra.git/git-upload-pack", "Git Clone - git-upload-pack", "KEY/infra"},

		{validation.GitHubEnterprise, http.MethodGet, "/api/v3/repos/octocats/infra/check-suites/12/check-runs", "List Check Runs in Check Suite", "octocats/infra"},
		{validation.GitHubEnterprise, http.MethodPost, "/api/v3/app-manifests/abc123/conversions", "Create App From Manifest", ""},
		{validation.GitHubEnterprise, http.MethodGet, "/api/v3/app/hook/config", "Get App Webhook Configuration", ""},
		{validation.GitHubEnterprise, http.MethodPatch, "/api/v3/app/hook/config", "Update App Webhook Configuration", ""},
		{validation.GitHubEnterprise, http.MethodGet, "/octocats/infra.git/info/refs", "Git Clone - info/refs", "octocats/infra"},
		{validation.GitHubEnterprise, http.MethodPost, "/octocats/infra.git/git-upload-pack", "Git Clone - git-upload-pack", "octocats/infra"},
	} {
		t.Run(string(tc.vendor)+" "+tc.method+" "+tc.path, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, "https://vcs.myorg.com"+tc.path, nil)
			require.NoError(t, err)

			name, repo, err := MatchRequest(tc.vendor, req)
			if tc.wantName == "" {
				require.ErrorIs(t, err, ErrNoMatch)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantName, name)
			assert.Equal(t, tc.wantRepo, repo)
		})
	}
}
