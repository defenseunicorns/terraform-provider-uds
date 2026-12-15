// Copyright 2026 Defense Unicorns
// SPDX-License-Identifier: AGPL-3.0-or-later OR LicenseRef-Defense-Unicorns-Commercial

package acc

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/sigstore/cosign/v3/pkg/cosign"
	"github.com/stretchr/testify/require"
)

// Unlike the framework-based acceptance tests, this test exercises the built
// provider executable through OpenTofu to cover startup and embedded Zarf actions.
func TestAccEmbeddedZarf(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test requires TF_ACC")
	}

	tofu, err := exec.LookPath("tofu")
	require.NoError(t, err)
	provider, err := filepath.Abs("../../build/terraform-provider-uds")
	require.NoError(t, err)
	require.FileExists(t, provider, "run uds run build before running this test directly")
	tofuConfig, err := filepath.Abs("../../.tofurc.dev")
	require.NoError(t, err)
	require.FileExists(t, tofuConfig)
	fixture, err := filepath.Abs("fixtures/zarf_embedded")
	require.NoError(t, err)

	work := t.TempDir()
	registryServer := httptest.NewServer(registry.New(registry.Logger(log.New(io.Discard, "", 0))))
	t.Cleanup(registryServer.Close)
	registryHost := strings.TrimPrefix(registryServer.URL, "http://")
	writeRPMFixtureImage(t, filepath.Join(work, "rpm-image.tar"))

	keys, err := cosign.GenerateKeyPair(func(bool) ([]byte, error) { return []byte("fixture"), nil })
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(work, "fixture.key"), keys.PrivateBytes, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(work, "fixture.pub"), keys.PublicBytes, 0o600))

	nested := filepath.Join(work, "nested")
	require.NoError(t, os.Mkdir(nested, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(nested, "zarf.yaml"), fmt.Appendf(nil, `kind: ZarfPackageConfig
metadata:
  name: embedded-zarf-sbom
  version: 0.1.0
components:
  - name: rpm-image
    required: true
    images:
      - %s/rpm-image:1.0
`, registryHost), 0o600))

	run := func(binary string, args ...string) (string, error) {
		// Cleanup runs after t.Context is canceled, so bound each command separately.
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Dir = work
		cmd.Env = append(os.Environ(),
			"TF_CLI_CONFIG_FILE="+tofuConfig,
			"DOCKER_CONFIG="+filepath.Join(work, "docker"),
			"ZARF_CACHE="+filepath.Join(work, "cache"),
			"SYFT_CHECK_FOR_APP_UPDATE=false",
			"FIXTURE_REGISTRY="+registryHost,
			"FIXTURE_CHART="+filepath.Join(fixture, "chart"),
			"FIXTURE_ARCH="+runtime.GOARCH,
		)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// Only the nested package created by the deploy action needs an SBOM.
	out, err := run(provider, "zarf", "package", "create", fixture, "--skip-sbom", "--confirm")
	require.NoError(t, err, "%s", out)
	outerPackage := fmt.Sprintf("zarf-package-embedded-zarf-actions-%s-0.1.0.tar.zst", runtime.GOARCH)
	require.FileExists(t, filepath.Join(work, outerPackage))
	require.NoError(t, os.WriteFile(filepath.Join(work, "main.tf"), fmt.Appendf(nil, `terraform {
  required_providers {
    uds = { source = "defenseunicorns/uds" }
  }
}

provider "uds" {
  zarf_cache_path = %q
}

resource "uds_package" "actions" {
  source = %q
  architecture = %q
  signature_verification = { verify = false }
}
`, filepath.Join(work, "cache"), filepath.Join(work, outerPackage), runtime.GOARCH), 0o600))

	// OpenTofu's dev override launches the built provider directly; init would
	// resolve the published provider instead of testing this checkout.
	t.Cleanup(func() {
		out, err := run(tofu, "destroy", "-no-color", "-input=false", "-auto-approve")
		if err != nil {
			t.Errorf("destroy embedded Zarf fixture: %v\n%s", err, out)
		}
	})
	out, err = run(tofu, "apply", "-no-color", "-input=false", "-auto-approve")
	require.NoError(t, err, "%s", out)
	pulled := fmt.Sprintf("zarf-package-embedded-zarf-sbom-%s-0.1.0.tar.zst", runtime.GOARCH)
	require.FileExists(t, filepath.Join(work, "pulled", pulled), "%s", out)
}
