package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestValidationFlags(t *testing.T) {
	cmd := &cli.Command{
		Flags: app.Flags,
		Action: func(_ context.Context, cmd *cli.Command) error {
			assert.True(t, cmd.Bool(flagUseAllowlist.Name))
			assert.Equal(t, "blocklist.yml", cmd.String(flagBlocklistPath.Name))
			return nil
		},
	}

	require.NoError(t, cmd.Run(t.Context(), []string{
		"spacelift-vcs-agent",
		"--token=token",
		"--target-base-endpoint=https://example.com",
		"--vendor=gitlab",
		"--use-allowlist",
		"--blocklist-path=blocklist.yml",
	}))
}
