// Copyright 2024-2026 Defense Unicorns
// SPDX-License-Identifier: AGPL-3.0-or-later OR LicenseRef-Defense-Unicorns-Commercial

package acc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"text/template"

	gcrRegistry "github.com/google/go-containerregistry/pkg/registry"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	zarfCluster "github.com/zarf-dev/zarf/src/pkg/cluster"
	zarfPackager "github.com/zarf-dev/zarf/src/pkg/packager"
	"github.com/zarf-dev/zarf/src/pkg/packager/filters"
	"github.com/zarf-dev/zarf/src/pkg/packager/layout"
	zarfState "github.com/zarf-dev/zarf/src/pkg/state"
	zarfTypes "github.com/zarf-dev/zarf/src/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"oras.land/oras-go/v2/registry"
)

const (
	// renovate: datasource=github-tags depName=zarf-dev/zarf
	initPackageVersion = "v1.1.0"

	// renovate: datasource=github-tags depName=zarf-dev/zarf
	betaInitPackageVersion = "v1.1.0"

	// renovate: datasource=docker depName=ghcr.io/defenseunicorns/packages/uds/core-crds versioning=semver extractVersion=^(?<version>.*)-upstream$
	udsCoreCRDsPackageVersion = "1.18.0"

	// renovate: datasource=docker depName=ghcr.io/defenseunicorns/packages/uds/nginx versioning=semver extractVersion=^(?<version>.*)-upstream$
	udsNginxPackageVersion = "1.31.1-uds.1"

	udsPackageFlavor = "upstream"
)

func buildZarfValuesFixture(t *testing.T) string {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/zarf_values")
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()

	cmd := exec.Command(
		"uds",
		"zarf",
		"package",
		"create",
		fixtureDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--features", "values=true",
		"--output", outputDir,
		"--skip-sbom",
		"--no-progress",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build values package: %v\n%s", err, output)
	}

	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-zarf-values-%s-0.1.0.tar.zst", runtime.GOARCH))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected values package at %s: %v\n%s", packagePath, err, output)
	}
	return packagePath
}

func buildZarfLifecycleFixture(t *testing.T) string {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/zarf_lifecycle")
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()

	cmd := exec.Command(
		"uds",
		"zarf",
		"package",
		"create",
		fixtureDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--output", outputDir,
		"--skip-sbom",
		"--no-progress",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build lifecycle package: %v\n%s", err, output)
	}

	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-zarf-lifecycle-%s-0.1.0.tar.zst", runtime.GOARCH))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected lifecycle package at %s: %v\n%s", packagePath, err, output)
	}
	return packagePath
}

func buildZarfBetaLifecycleFixture(t *testing.T) string {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/zarf_beta_lifecycle")
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()

	cmd := exec.Command(
		"uds",
		"zarf",
		"package",
		"create",
		fixtureDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--features", "v1beta1=true,values=true",
		"--output", outputDir,
		"--skip-sbom",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build beta lifecycle package: %v\n%s", err, output)
	}

	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-zarf-beta-lifecycle-%s-0.1.0.tar.zst", runtime.GOARCH))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected beta lifecycle package at %s: %v\n%s", packagePath, err, output)
	}
	return packagePath
}

func buildFailedPackageFixture(t *testing.T) string {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/failed_package")
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()

	cmd := exec.Command(
		"uds",
		"zarf",
		"package",
		"create",
		fixtureDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--output", outputDir,
		"--skip-sbom",
		"--no-progress",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build failed package: %v\n%s", err, output)
	}

	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-failed-package-%s-0.1.0.tar.zst", runtime.GOARCH))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected failed package at %s: %v\n%s", packagePath, err, output)
	}
	return packagePath
}

func buildMutableDigestFixture(t *testing.T, variant string) string {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/mutable_digest")
	if err != nil {
		t.Fatal(err)
	}
	packageDir := filepath.Join(t.TempDir(), "mutable-digest")
	if err := os.CopyFS(packageDir, os.DirFS(fixtureDir)); err != nil {
		t.Fatalf("failed to copy mutable digest fixture: %v", err)
	}
	manifestPath := filepath.Join(packageDir, "manifests", "configmap.yaml")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	manifest = bytes.ReplaceAll(manifest, []byte("MUTABLE_VARIANT"), []byte(variant))
	if err := os.WriteFile(manifestPath, manifest, 0o600); err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()
	cmd := exec.Command(
		"uds",
		"zarf",
		"package",
		"create",
		packageDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--output", outputDir,
		"--skip-sbom",
		"--no-progress",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build mutable digest package %q: %v\n%s", variant, err, output)
	}

	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-mutable-digest-%s-0.1.0.tar.zst", runtime.GOARCH))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected mutable digest package at %s: %v\n%s", packagePath, err, output)
	}
	return packagePath
}

func publishMutableDigestFixture(t *testing.T, packagePath, registryURL string) string {
	t.Helper()
	ctx := context.Background()
	pkgLayout, err := zarfPackager.LoadPackage(ctx, packagePath, zarfPackager.LoadOptions{
		Architecture:         runtime.GOARCH,
		Filter:               filters.Empty(),
		VerificationStrategy: layout.VerifyNever,
	})
	if err != nil {
		t.Fatalf("failed to load mutable digest package: %v", err)
	}
	defer func() {
		if err := pkgLayout.Cleanup(); err != nil {
			t.Errorf("failed to clean up mutable digest package: %v", err)
		}
	}()

	destination, err := registry.ParseReference(strings.TrimPrefix(registryURL, "http://") + "/packages")
	if err != nil {
		t.Fatal(err)
	}
	_, err = zarfPackager.PublishPackage(ctx, pkgLayout, destination, zarfPackager.PublishPackageOptions{
		Tag:           "dev",
		RemoteOptions: zarfTypes.RemoteOptions{PlainHTTP: true},
	})
	if err != nil {
		t.Fatalf("failed to publish mutable digest package: %v", err)
	}
	return pkgLayout.Digest()
}

func mutableDigestPackageConfig(registryURL string) string {
	registryHost := strings.TrimPrefix(registryURL, "http://")
	return fmt.Sprintf(`
provider "uds" {
  insecure_force_http = true
}

resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/init:%s"
  architecture = "%s"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/release\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "mutable_digest" {
  depends_on   = [uds_package.init]
  source       = "oci://%s/packages/mutable-digest:dev"
  architecture = "%s"

  signature_verification = {
    verify = false
  }
}
`, initPackageVersion, runtime.GOARCH, registryHost, runtime.GOARCH)
}

func checkMutableDigestPackage(expectedDigest *string, expectedVariant string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		digest := *expectedDigest
		resourceState := state.RootModule().Resources["uds_package.mutable_digest"]
		if resourceState == nil || resourceState.Primary == nil {
			return fmt.Errorf("expected mutable digest package state")
		}
		if actual := resourceState.Primary.Attributes["source_digest"]; actual != digest {
			return fmt.Errorf("expected source_digest %q, got %q", digest, actual)
		}
		if actual := resourceState.Primary.Attributes["metadata.digest"]; actual != digest {
			return fmt.Errorf("expected metadata.digest %q, got %q", digest, actual)
		}

		clientset, err := acceptanceKubernetesClient()
		if err != nil {
			return err
		}
		deployedPackageRef := zarfState.DeployedPackage{Name: "mutable-digest"}
		secret, err := clientset.CoreV1().Secrets(zarfState.ZarfNamespaceName).Get(context.Background(), deployedPackageRef.GetSecretName(), metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get mutable digest package state secret: %w", err)
		}
		var deployedPackage zarfState.DeployedPackage
		if err := json.Unmarshal(secret.Data["data"], &deployedPackage); err != nil {
			return fmt.Errorf("failed to decode mutable digest package state: %w", err)
		}
		if deployedPackage.Digest != digest {
			return fmt.Errorf("expected deployed digest %q, got %q", digest, deployedPackage.Digest)
		}
		configMap, err := clientset.CoreV1().ConfigMaps("default").Get(context.Background(), "mutable-digest", metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get mutable digest fixture ConfigMap: %w", err)
		}
		if actual := configMap.Data["variant"]; actual != expectedVariant {
			return fmt.Errorf("expected deployed variant %q, got %q", expectedVariant, actual)
		}
		return nil
	}
}

func TestAccPackageResourceMutableOCITagDigest(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	registryServer := httptest.NewServer(gcrRegistry.New(gcrRegistry.Logger(log.New(io.Discard, "", 0))))
	defer registryServer.Close()
	packageA := buildMutableDigestFixture(t, "package-a")
	packageB := buildMutableDigestFixture(t, "package-b")
	digestA := publishMutableDigestFixture(t, packageA, registryServer.URL)
	digestB := ""
	config := mutableDigestPackageConfig(registryServer.URL)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.mutable_digest", "metadata.version", "0.1.0"),
					checkMutableDigestPackage(&digestA, "package-a"),
				),
			},
			{
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				PreConfig: func() {
					digestB = publishMutableDigestFixture(t, packageB, registryServer.URL)
					if digestB == digestA {
						t.Fatalf("expected changed package content to produce a new digest, got %s", digestB)
					}
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.mutable_digest", "metadata.version", "0.1.0"),
					checkMutableDigestPackage(&digestB, "package-b"),
				),
			},
			{
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}
func buildPackageAdoptionFixtures(t *testing.T, version string) (string, string) {
	t.Helper()

	fixtureDir, err := filepath.Abs("fixtures/package_adoption")
	if err != nil {
		t.Fatal(err)
	}
	outputDir := t.TempDir()
	sourcePackageDir := filepath.Join(fixtureDir, "package")

	packageCmd := exec.Command(
		"uds", "zarf", "package", "create", sourcePackageDir,
		"--architecture", runtime.GOARCH,
		"--set", "VERSION="+version,
		"--confirm",
		"--output", outputDir,
		"--skip-sbom",
	)
	if output, err := packageCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build package adoption fixture: %v\n%s", err, output)
	}
	packagePath := filepath.Join(outputDir, fmt.Sprintf("zarf-package-adoption-canonical-%s-%s.tar.zst", runtime.GOARCH, version))
	if _, err := os.Stat(packagePath); err != nil {
		t.Fatalf("expected package adoption fixture at %s: %v", packagePath, err)
	}

	// Build one canonical Zarf package, then copy those exact archive bytes to
	// the filename UDS expects for the aliased bundle entry. UDS CLI applies the
	// bundle entry name override when it deploys the resulting bundle.
	bundleDir := t.TempDir()
	stagedPackageDir := filepath.Join(bundleDir, "package")
	if err := os.MkdirAll(stagedPackageDir, 0o755); err != nil {
		t.Fatal(err)
	}
	packageBytes, err := os.ReadFile(packagePath)
	if err != nil {
		t.Fatal(err)
	}
	aliasPackagePath := filepath.Join(stagedPackageDir, fmt.Sprintf("zarf-package-adoption-alias-%s-%s.tar.zst", runtime.GOARCH, version))
	if err := os.WriteFile(aliasPackagePath, packageBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	bundleDefinition, err := os.ReadFile(filepath.Join(fixtureDir, "uds-bundle.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	bundleDefinition = bytes.ReplaceAll(bundleDefinition, []byte("0.1.0"), []byte(version))
	if err := os.WriteFile(filepath.Join(bundleDir, "uds-bundle.yaml"), bundleDefinition, 0o600); err != nil {
		t.Fatal(err)
	}

	bundleCmd := exec.Command(
		"uds", "create", bundleDir,
		"--architecture", runtime.GOARCH,
		"--confirm",
		"--output", outputDir,
	)
	if output, err := bundleCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build package adoption bundle: %v\n%s", err, output)
	}
	bundlePath := filepath.Join(outputDir, fmt.Sprintf("uds-bundle-package-adoption-%s-%s.tar.zst", runtime.GOARCH, version))
	if _, err := os.Stat(bundlePath); err != nil {
		t.Fatalf("expected package adoption bundle at %s: %v", bundlePath, err)
	}
	return packagePath, bundlePath
}

func deployBundleWithAliasedPackage(t *testing.T, bundlePath string) {
	t.Helper()
	cmd := exec.Command("uds", "deploy", bundlePath, "--confirm")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to deploy bundle with aliased package: %v\n%s", err, output)
	}
}

func deployCanonicalPackageAdoptionFixture(t *testing.T, packagePath string) {
	t.Helper()
	cmd := exec.Command("uds", "zarf", "package", "deploy", packagePath, "--namespace", "adoption-test", "--confirm")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to deploy canonical package adoption fixture: %v\n%s", err, output)
	}
}

func packageAdoptionConfig(packagePath, resourceName string) string {
	return fmt.Sprintf(`
resource "uds_package" %q {
  source       = %q
  architecture = %q
  namespace    = "adoption-test"

  signature_verification = {
    verify = false
  }
}
`, resourceName, packagePath, runtime.GOARCH)
}

func packageAdoptionRemovedConfig(resourceName string) string {
	return fmt.Sprintf(`
removed {
  from = uds_package.%s

  lifecycle {
    destroy = false
  }
}
`, resourceName)
}

func checkPackageAdoptionIdentities(present, absent []zarfState.DeployedPackage) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		clientset, err := acceptanceKubernetesClient()
		if err != nil {
			return err
		}
		for _, pkg := range present {
			if _, err := clientset.CoreV1().Secrets(zarfState.ZarfNamespaceName).Get(context.Background(), pkg.GetSecretName(), metav1.GetOptions{}); err != nil {
				return fmt.Errorf("expected package identity %s: %w", pkg.GetSecretName(), err)
			}
		}
		for _, pkg := range absent {
			if _, err := clientset.CoreV1().Secrets(zarfState.ZarfNamespaceName).Get(context.Background(), pkg.GetSecretName(), metav1.GetOptions{}); err == nil {
				return fmt.Errorf("unexpected package identity %s", pkg.GetSecretName())
			} else if !apierrors.IsNotFound(err) {
				return fmt.Errorf("failed checking package identity %s: %w", pkg.GetSecretName(), err)
			}
		}
		return nil
	}
}

func cleanupPackageAdoptionIdentity(t *testing.T, pkg zarfState.DeployedPackage) {
	t.Helper()
	clientset, err := acceptanceKubernetesClient()
	if err != nil {
		t.Logf("could not initialize package adoption cleanup: %v", err)
		return
	}
	err = clientset.CoreV1().Secrets(zarfState.ZarfNamespaceName).Delete(context.Background(), pkg.GetSecretName(), metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		t.Logf("could not clean up package adoption identity %s: %v", pkg.GetSecretName(), err)
	}
	err = clientset.CoreV1().ConfigMaps("adoption-test").Delete(context.Background(), "package-adoption-marker", metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		t.Logf("could not clean up package adoption marker: %v", err)
	}
}

func cleanupPackageAdoptionNamespace(t *testing.T) {
	t.Helper()
	clientset, err := acceptanceKubernetesClient()
	if err != nil {
		t.Logf("could not initialize package adoption namespace cleanup: %v", err)
		return
	}
	err = clientset.CoreV1().Namespaces().Delete(context.Background(), "adoption-test", metav1.DeleteOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		t.Logf("could not clean up package adoption namespace: %v", err)
	}
}

var testAccPackageResourceConfig = fmt.Sprintf(`
resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/init:%s"
  architecture = "%s"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/release\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}
`, initPackageVersion, runtime.GOARCH)

func TestAccPackageResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccPackageResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.init", "id", "init"),
					resource.TestCheckResourceAttr("uds_package.init", "metadata.version", initPackageVersion),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccPackageResourceAdoptionSafety(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}
	t.Cleanup(func() { cleanupPackageAdoptionNamespace(t) })

	t.Run("provisional alias import is read only and removable from state", func(t *testing.T) {
		packagePath, bundlePath := buildPackageAdoptionFixtures(t, "0.1.0")
		alias := zarfState.DeployedPackage{Name: "adoption-alias", NamespaceOverride: "adoption-test"}
		canonical := zarfState.DeployedPackage{Name: "adoption-canonical", NamespaceOverride: "adoption-test"}
		deployBundleWithAliasedPackage(t, bundlePath)
		t.Cleanup(func() { cleanupPackageAdoptionIdentity(t, alias) })
		if err := checkPackageAdoptionIdentities([]zarfState.DeployedPackage{alias}, []zarfState.DeployedPackage{canonical})(nil); err != nil {
			t.Fatal(err)
		}
		config := packageAdoptionConfig(packagePath, "alias")

		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { testAccPreCheck(t) },
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					ResourceName:    "uds_package.alias",
					Config:          config,
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithID,
					ImportStateId:   "adoption-test:adoption-alias",
					ExpectError:     regexp.MustCompile(`Cannot manage package whose deployed name differs from its package-defined name`),
				},
				{
					ResourceName:       "uds_package.alias",
					Config:             config,
					ImportState:        true,
					ImportStateId:      "adoption-test:adoption-alias",
					ImportStatePersist: true,
				},
				{
					Config:      config,
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`Cannot manage package whose deployed name differs from its package-defined name`),
				},
				{
					Config: packageAdoptionRemovedConfig("alias"),
					Check:  checkPackageAdoptionIdentities([]zarfState.DeployedPackage{alias}, []zarfState.DeployedPackage{canonical}),
				},
			},
		})
	})

	t.Run("canonical import and redeployment retain one identity", func(t *testing.T) {
		packagePath, _ := buildPackageAdoptionFixtures(t, "0.1.0")
		alias := zarfState.DeployedPackage{Name: "adoption-alias", NamespaceOverride: "adoption-test"}
		canonical := zarfState.DeployedPackage{Name: "adoption-canonical", NamespaceOverride: "adoption-test"}
		deployCanonicalPackageAdoptionFixture(t, packagePath)
		t.Cleanup(func() { cleanupPackageAdoptionIdentity(t, canonical) })
		if err := checkPackageAdoptionIdentities([]zarfState.DeployedPackage{canonical}, []zarfState.DeployedPackage{alias})(nil); err != nil {
			t.Fatal(err)
		}
		config := packageAdoptionConfig(packagePath, "canonical")
		updatedPackagePath, _ := buildPackageAdoptionFixtures(t, "0.2.0")
		updatedConfig := packageAdoptionConfig(updatedPackagePath, "canonical")

		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { testAccPreCheck(t) },
			ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
			Steps: []resource.TestStep{
				{
					ResourceName:    "uds_package.canonical",
					Config:          config,
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithID,
					ImportStateId:   "adoption-test:adoption-canonical",
					// Zarf's deployed state cannot reconstruct all configured inputs, so
					// configuration-driven import currently plans a follow-up deployment.
					ExpectNonEmptyPlan: true,
				},
				{
					ResourceName:       "uds_package.canonical",
					Config:             config,
					ImportState:        true,
					ImportStateId:      "adoption-test:adoption-canonical",
					ImportStatePersist: true,
				},
				{
					Config: updatedConfig,
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("uds_package.canonical", "id", "adoption-test:adoption-canonical"),
						resource.TestCheckResourceAttr("uds_package.canonical", "name", "adoption-canonical"),
						resource.TestCheckResourceAttr("uds_package.canonical", "metadata.version", "0.2.0"),
						checkPackageAdoptionIdentities([]zarfState.DeployedPackage{canonical}, []zarfState.DeployedPackage{alias}),
					),
				},
			},
		})
	})
}

var testAccPackageResourceRemoteValuesConfig = fmt.Sprintf(`
resource "uds_package" "nginx" {
  source       = "oci://ghcr.io/defenseunicorns/packages/uds/nginx:%s-%s"
  architecture = "%s"

  signature_verification = {
    verify = false
  }

  values = {
    nginx = {
      replicaCount = 1
    }
  }
}
`, udsNginxPackageVersion, udsPackageFlavor, runtime.GOARCH)

var testAccPackageResourceRemoteValuesInvalidPathConfig = fmt.Sprintf(`
resource "uds_package" "nginx" {
  source       = "oci://ghcr.io/defenseunicorns/packages/uds/nginx:%s-%s"
  architecture = "%s"

  signature_verification = {
    verify = false
  }

  values = {
    nginx = {
      definitely_unexposed_by_nginx_values_test = "invalid"
    }
  }
}
`, udsNginxPackageVersion, udsPackageFlavor, runtime.GOARCH)

var testAccPackageResourcePlanValidationDisabledConfig = fmt.Sprintf(`
provider "uds" {
  validate_packages_on_plan = false
}

resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/init:values-test-missing"
  architecture = "%s"
  optional_components = ["definitely-not-a-component"]

  signature_verification = {
    public_key = "unused-test-key"
  }

  values = {
    definitely_unexposed_by_zarf_init_values_test = "deferred"
  }
}
`, runtime.GOARCH)

func TestAccPackageResourcePlanValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Remote packages load metadata during plan so configured values can be
			// validated before apply.
			{
				Config:             testAccPackageResourceRemoteValuesConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config:   testAccPackageResourceRemoteValuesInvalidPathConfig,
				PlanOnly: true,
				ExpectError: regexp.MustCompile(
					`Additional property definitely_unexposed_by_nginx_values_test is not\s+allowed`,
				),
			},
			// Disabling package validation on plan skips package-dependent checks,
			// including digest resolution for an unavailable source.
			{
				Config:             testAccPackageResourcePlanValidationDisabledConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccPackageResourceBetaVariablesPlanValidation(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	packagePath := buildZarfBetaLifecycleFixture(t)
	config := fmt.Sprintf(`
resource "uds_package" "beta_variables" {
  source       = %q
  architecture = %q

  signature_verification = {
    verify = false
  }

  vars = [{
    name  = "EXAMPLE"
    value = "value"
  }]
}
`, packagePath, runtime.GOARCH)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:      config,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`Zarf v1beta1 packages do not support vars`),
		}},
	})
}

type zarfValuesTestConfig struct {
	PackagePath       string
	InitPackageSource string
	CoreCRDsSource    string
	CoreCRDsVersion   string
	NginxSource       string
	Architecture      string
	AnnotationVersion string
	Message           string
	Secret            string
	Enabled           bool
	Replicas          int
	ListItemOne       string
	ListItemTwo       string
	AppLabel          string
	NginxReplicas     int
	NginxAnnotation   string
}

func renderZarfValuesPackageConfig(t *testing.T, config zarfValuesTestConfig) string {
	t.Helper()

	const configTemplate = `
locals {
  test_version = "{{ .AnnotationVersion }}"
}

resource "terraform_data" "example" {
  input = {
    version = local.test_version
  }

  triggers_replace = [local.test_version]
}

resource "uds_package" "init" {
  source       = "{{ .InitPackageSource }}"
  architecture = "{{ .Architecture }}"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/release\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "values" {
  depends_on   = [uds_package.init]
  source       = "{{ .PackagePath }}"
  architecture = "{{ .Architecture }}"
  namespace    = "zarf-values"

  signature_verification = {
    verify = false
  }

  values = {
    config = {
      annotations = {
        test-id      = terraform_data.example.id
        test-version = local.test_version
      }
      settings = {
        message = "{{ .Message }}"
      }
      enabled = {{ .Enabled }}
      items = [
        "{{ .ListItemOne }}",
        "{{ .ListItemTwo }}",
      ]
      labels = {
        app = "{{ .AppLabel }}"
      }
      replicas = {{ .Replicas }}
    }
  }

  sensitive_values = {
    config = {
      settings = {
        secret = "{{ .Secret }}"
      }
    }
  }
}

resource "uds_package" "uds_crds" {
  depends_on = [uds_package.init]

  source       = "{{ .CoreCRDsSource }}"
  architecture = "{{ .Architecture }}"
  signature_verification = {
    keyless = {
      certificate_identity    = "https://github.com/defenseunicorns/uds-core/.github/workflows/publish.yaml@refs/tags/v{{ .CoreCRDsVersion }}"
      certificate_oidc_issuer = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "nginx" {
  depends_on = [uds_package.init, uds_package.uds_crds]

  source       = "{{ .NginxSource }}"
  architecture = "{{ .Architecture }}"

  signature_verification = {
    verify = false
  }

  values = {
    nginx = {
      replicaCount = {{ .NginxReplicas }}
      podAnnotations = {
        "example.com/source" = "{{ .NginxAnnotation }}"
      }
    }
  }
}
`

	tmpl, err := template.New("zarf values package config").Parse(configTemplate)
	if err != nil {
		t.Fatal(err)
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, config); err != nil {
		t.Fatal(err)
	}

	return rendered.String()
}

func checkAppliedZarfValuesResources(expectedConfig zarfValuesTestConfig) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		kubeconfigPath := os.Getenv("KUBECONFIG")
		if kubeconfigPath == "" {
			kubeconfigPath = clientcmd.RecommendedHomeFile
		}

		kubeClientConfig, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
		if err != nil {
			return fmt.Errorf("failed to build kubernetes config: %w", err)
		}
		clientset, err := kubernetes.NewForConfig(kubeClientConfig)
		if err != nil {
			return fmt.Errorf("failed to create kubernetes client: %w", err)
		}

		configMap, err := clientset.CoreV1().ConfigMaps("zarf-values").Get(context.Background(), "zarf-values", metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get values acceptance configmap: %w", err)
		}

		checks := []struct {
			label    string
			expected string
			actual   string
		}{
			{label: "configmap data.message", expected: expectedConfig.Message, actual: configMap.Data["message"]},
			{label: "configmap data.enabled", expected: strconv.FormatBool(expectedConfig.Enabled), actual: configMap.Data["enabled"]},
			{label: "configmap data.item-0", expected: expectedConfig.ListItemOne, actual: configMap.Data["item-0"]},
			{label: "configmap data.item-1", expected: expectedConfig.ListItemTwo, actual: configMap.Data["item-1"]},
			{label: "configmap data.replicas", expected: strconv.Itoa(expectedConfig.Replicas), actual: configMap.Data["replicas"]},
			{label: "configmap data.secret", expected: expectedConfig.Secret, actual: configMap.Data["secret"]},
			{label: "configmap label app", expected: expectedConfig.AppLabel, actual: configMap.Labels["app"]},
			{label: "configmap annotation test-version", expected: expectedConfig.AnnotationVersion, actual: configMap.Annotations["test-version"]},
		}
		for _, check := range checks {
			if check.actual != check.expected {
				return fmt.Errorf("expected %s %q, got %q", check.label, check.expected, check.actual)
			}
		}
		if actual := configMap.Annotations["test-id"]; actual == "" {
			return fmt.Errorf("expected configmap annotation test-id to be set")
		}

		deployment, err := clientset.AppsV1().Deployments("nginx").Get(context.Background(), "nginx", metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get nginx deployment: %w", err)
		}
		if deployment.Spec.Replicas == nil {
			return fmt.Errorf("expected nginx deployment replicas to be set")
		}
		if actual := int(*deployment.Spec.Replicas); actual != expectedConfig.NginxReplicas {
			return fmt.Errorf("expected nginx deployment replicas %d, got %d", expectedConfig.NginxReplicas, actual)
		}
		if actual := deployment.Spec.Template.Annotations["example.com/source"]; actual != expectedConfig.NginxAnnotation {
			return fmt.Errorf("expected nginx pod annotation example.com/source %q, got %q", expectedConfig.NginxAnnotation, actual)
		}

		return nil
	}
}

func checkZarfValuesResourcesDestroyed(_ *terraform.State) error {
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		kubeconfigPath = clientcmd.RecommendedHomeFile
	}

	kubeClientConfig, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to build kubernetes config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	checks := []struct {
		label string
		get   func() error
	}{
		{
			label: "values acceptance configmap",
			get: func() error {
				_, err := clientset.CoreV1().ConfigMaps("zarf-values").Get(context.Background(), "zarf-values", metav1.GetOptions{})
				return err
			},
		},
		{
			label: "nginx deployment",
			get: func() error {
				_, err := clientset.AppsV1().Deployments("nginx").Get(context.Background(), "nginx", metav1.GetOptions{})
				return err
			},
		},
	}
	for _, check := range checks {
		if err := check.get(); err != nil && !apierrors.IsNotFound(err) {
			return fmt.Errorf("failed to check %s cleanup: %w", check.label, err)
		} else if err == nil {
			return fmt.Errorf("expected %s to be deleted", check.label)
		}
	}

	return nil
}

func renderZarfLifecyclePackageConfig(packagePath string) string {
	return fmt.Sprintf(`
resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/init:%s"
  architecture = "%s"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/release\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "lifecycle" {
  depends_on   = [uds_package.init]
  source       = %q
  architecture = "%s"

  signature_verification = {
    verify = false
  }
}
`, initPackageVersion, runtime.GOARCH, packagePath, runtime.GOARCH)
}

func checkAppliedZarfLifecycleResources(_ *terraform.State) error {
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		kubeconfigPath = clientcmd.RecommendedHomeFile
	}

	kubeClientConfig, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to build kubernetes config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	actionMarkers, err := clientset.CoreV1().ConfigMaps("default").Get(context.Background(), "zarf-lifecycle-action-markers", metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get action marker configmap: %w", err)
	}
	for label, expected := range map[string]string{
		"non-muted-action-marker": "non-muted-action-marker",
		"muted-action-marker":     "muted-action-marker",
	} {
		if actual := actionMarkers.Data[label]; actual != expected {
			return fmt.Errorf("expected %s marker %q, got %q", label, expected, actual)
		}
	}

	packageState, err := clientset.CoreV1().ConfigMaps("default").Get(context.Background(), "zarf-lifecycle-package-state", metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get managed package-state configmap: %w", err)
	}
	if actual := packageState.Data["fixture"]; actual != "zarf-lifecycle-package-state" {
		return fmt.Errorf("expected managed package-state marker %q, got %q", "zarf-lifecycle-package-state", actual)
	}

	return nil
}

func checkZarfLifecycleResourcesDestroyed(_ *terraform.State) error {
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		kubeconfigPath = clientcmd.RecommendedHomeFile
	}

	kubeClientConfig, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to build kubernetes config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	_, err = clientset.CoreV1().ConfigMaps("default").Get(context.Background(), "zarf-lifecycle-action-markers", metav1.GetOptions{})
	if err == nil {
		return fmt.Errorf("expected action marker configmap to be deleted")
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to check action marker cleanup: %w", err)
	}

	_, err = clientset.CoreV1().ConfigMaps("default").Get(context.Background(), "zarf-lifecycle-package-state", metav1.GetOptions{})
	if err == nil {
		return fmt.Errorf("expected managed fixture configmap to be deleted")
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to check managed fixture cleanup: %w", err)
	}

	return nil
}

func renderZarfBetaLifecyclePackageConfig(packagePath, marker, token string, includeOptional bool) string {
	optionalComponents := "[]"
	if includeOptional {
		optionalComponents = `["optional"]`
	}
	return fmt.Sprintf(`
resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/v1beta1/init:%s"
  architecture = "%s"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/publish-v1beta1-init-package\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "beta_lifecycle" {
  depends_on   = [uds_package.init]
  source              = %q
  architecture        = "%s"
  optional_components = %s
  values = {
    marker = %q
  }
  sensitive_values = {
    token = %q
  }

  signature_verification = {
    verify = false
  }
}
`, betaInitPackageVersion, runtime.GOARCH, packagePath, runtime.GOARCH, optionalComponents, marker, token)
}

func checkZarfBetaLifecycleResources(marker string, optionalPresent, removalPresent bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		clientset, err := acceptanceKubernetesClient()
		if err != nil {
			return err
		}

		configMaps := clientset.CoreV1().ConfigMaps("default")
		if _, err := configMaps.Get(context.Background(), "zarf-beta-lifecycle-package-state", metav1.GetOptions{}); err != nil {
			return fmt.Errorf("failed to get beta lifecycle package-state configmap: %w", err)
		}
		for name, present := range map[string]bool{
			"zarf-beta-lifecycle-action-marker":            true,
			"zarf-beta-lifecycle-optional-marker":          optionalPresent,
			"zarf-beta-lifecycle-component-removal-marker": removalPresent,
		} {
			configMap, err := configMaps.Get(context.Background(), name, metav1.GetOptions{})
			if present && err != nil {
				return fmt.Errorf("failed to get beta lifecycle configmap %s: %w", name, err)
			}
			if !present && err == nil {
				return fmt.Errorf("expected beta lifecycle configmap %s to be absent", name)
			}
			if !present && !apierrors.IsNotFound(err) {
				return fmt.Errorf("failed to check beta lifecycle configmap %s: %w", name, err)
			}
			if present && configMap.Data["marker"] != marker {
				return fmt.Errorf("expected beta lifecycle configmap %s marker %q, got %q", name, marker, configMap.Data["marker"])
			}
		}
		return nil
	}
}

func checkZarfBetaLifecycleResourcesDestroyed(_ *terraform.State) error {
	clientset, err := acceptanceKubernetesClient()
	if err != nil {
		return err
	}
	configMaps := clientset.CoreV1().ConfigMaps("default")
	for _, name := range []string{
		"zarf-beta-lifecycle-action-marker",
		"zarf-beta-lifecycle-component-removal-marker",
		"zarf-beta-lifecycle-optional-marker",
		"zarf-beta-lifecycle-package-state",
	} {
		_, err := configMaps.Get(context.Background(), name, metav1.GetOptions{})
		if err == nil {
			return fmt.Errorf("expected beta lifecycle configmap %s to be deleted", name)
		}
		if !apierrors.IsNotFound(err) {
			return fmt.Errorf("failed to check beta lifecycle configmap %s cleanup: %w", name, err)
		}
	}
	return nil
}

func TestAccPackageResourceZarfValues(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	packagePath := buildZarfValuesFixture(t)
	initialValues := zarfValuesTestConfig{
		PackagePath:       packagePath,
		InitPackageSource: fmt.Sprintf("oci://ghcr.io/zarf-dev/packages/init:%s", initPackageVersion),
		CoreCRDsSource:    fmt.Sprintf("oci://ghcr.io/defenseunicorns/packages/uds/core-crds:%s-%s", udsCoreCRDsPackageVersion, udsPackageFlavor),
		CoreCRDsVersion:   udsCoreCRDsPackageVersion,
		NginxSource:       fmt.Sprintf("oci://ghcr.io/defenseunicorns/packages/uds/nginx:%s-%s", udsNginxPackageVersion, udsPackageFlavor),
		Architecture:      runtime.GOARCH,
		AnnotationVersion: "0.1.0",
		Message:           "hello-values",
		Secret:            "sensitive-value",
		Enabled:           true,
		Replicas:          3,
		ListItemOne:       "alpha",
		ListItemTwo:       "bravo",
		AppLabel:          "zarf-values",
		NginxReplicas:     1,
		NginxAnnotation:   "terraform-provider-uds-initial",
	}
	updatedValues := initialValues
	updatedValues.AnnotationVersion = "0.1.1"
	updatedValues.Message = "updated-values"
	updatedValues.NginxReplicas = 2
	updatedValues.NginxAnnotation = "terraform-provider-uds-updated"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkZarfValuesResourcesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: renderZarfValuesPackageConfig(t, initialValues),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.values", "id", "zarf-values:zarf-values"),
					resource.TestCheckResourceAttr("uds_package.values", "metadata.version", "0.1.0"),
					resource.TestCheckResourceAttr("uds_package.uds_crds", "id", "core-crds"),
					resource.TestCheckResourceAttr("uds_package.uds_crds", "metadata.version", udsCoreCRDsPackageVersion),
					resource.TestCheckResourceAttr("uds_package.nginx", "id", "nginx"),
					resource.TestCheckResourceAttr("uds_package.nginx", "metadata.version", udsNginxPackageVersion),
					checkAppliedZarfValuesResources(initialValues),
				),
			},
			{
				Config: renderZarfValuesPackageConfig(t, updatedValues),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.values", "id", "zarf-values:zarf-values"),
					resource.TestCheckResourceAttr("uds_package.values", "metadata.version", "0.1.0"),
					resource.TestCheckResourceAttr("uds_package.uds_crds", "id", "core-crds"),
					resource.TestCheckResourceAttr("uds_package.uds_crds", "metadata.version", udsCoreCRDsPackageVersion),
					resource.TestCheckResourceAttr("uds_package.nginx", "id", "nginx"),
					resource.TestCheckResourceAttr("uds_package.nginx", "metadata.version", udsNginxPackageVersion),
					checkAppliedZarfValuesResources(updatedValues),
				),
			},
		},
	})
}

func TestAccPackageResourceZarfLifecycle(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	packagePath := buildZarfLifecycleFixture(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkZarfLifecycleResourcesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: renderZarfLifecyclePackageConfig(packagePath),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.lifecycle", "id", "zarf-lifecycle"),
					resource.TestCheckResourceAttr("uds_package.lifecycle", "metadata.version", "0.1.0"),
					checkAppliedZarfLifecycleResources,
				),
			},
		},
	})
}

func TestAccPackageResourceZarfBetaLifecycle(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	packagePath := buildZarfBetaLifecycleFixture(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkZarfBetaLifecycleResourcesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: renderZarfBetaLifecyclePackageConfig(packagePath, "initial", "initial-secret", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.init", "metadata.version", betaInitPackageVersion),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "id", "zarf-beta-lifecycle"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "metadata.version", "0.1.0"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "metadata.status", "Succeeded"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "optional_components.#", "1"),
					checkZarfBetaLifecycleResources("initial", true, false),
				),
			},
			{
				Config:   renderZarfBetaLifecyclePackageConfig(packagePath, "initial", "initial-secret", true),
				PlanOnly: true,
			},
			{
				ResourceName:  "uds_package.beta_lifecycle",
				ImportState:   true,
				ImportStateId: "zarf-beta-lifecycle",
			},
			{
				Config: renderZarfBetaLifecyclePackageConfig(packagePath, "updated", "updated-secret", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "id", "zarf-beta-lifecycle"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "metadata.version", "0.1.0"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "metadata.status", "Succeeded"),
					resource.TestCheckResourceAttr("uds_package.beta_lifecycle", "optional_components.#", "0"),
					checkZarfBetaLifecycleResources("updated", false, true),
				),
			},
		},
	})
}

func TestAccPackageResourceFailedCreateRetry(t *testing.T) {
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC=1")
	}

	packagePath := buildFailedPackageFixture(t)
	initialDigest := ""
	recoveryGeneration := 0

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             checkFailedPackageResourcesDestroyed,
		Steps: []resource.TestStep{
			{
				Config: renderFailedPackageConfig(packagePath, true, ""),
				ExpectError: regexp.MustCompile(
					`intentional acceptance-test\s+deployment failure`,
				),
			},
			{
				Config: renderFailedPackageConfig(packagePath, false, ""),
				// terraform-plugin-testing does not execute Check for an ExpectError
				// step. The successful same-address recovery below therefore verifies
				// Terraform's partial state indirectly: without the persisted state,
				// Create would reject the existing package as a duplicate.
				PreConfig: func() {
					deployedPackage, err := readFailedPackageState()
					if err != nil {
						t.Fatal(err)
					}
					if deployedPackage.Generation != 1 {
						t.Fatalf("expected initial package generation 1, got %d", deployedPackage.Generation)
					}
					if deployedPackage.Digest == "" {
						t.Fatal("expected non-empty failed package digest")
					}
					if len(deployedPackage.DeployedComponents) != 1 || deployedPackage.DeployedComponents[0].Status != zarfState.ComponentStatusFailed {
						t.Fatalf("expected failed component status, got %#v", deployedPackage.DeployedComponents)
					}
					if charts := deployedPackage.DeployedComponents[0].InstalledCharts; len(charts) != 1 || charts[0].Status != zarfState.ChartStatusFailed {
						t.Fatalf("expected failed installed chart status, got %#v", charts)
					}
					initialDigest = deployedPackage.Digest
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.failed", "id", "failed-package:failed-package"),
					resource.TestCheckResourceAttr("uds_package.failed", "metadata.status", "Succeeded"),
					checkRecoveredFailedPackageState(&initialDigest, &recoveryGeneration),
				),
			},
			{
				Config: renderFailedPackageConfig(packagePath, false, "subsequent-update"),
				Check:  checkSubsequentPackageUpdate(&recoveryGeneration, &initialDigest),
			},
		},
	})
}

func renderFailedPackageConfig(packagePath string, failDeployment bool, diagnosticValue string) string {
	return fmt.Sprintf(`
resource "uds_package" "failed" {
  source       = %q
  architecture = "%s"
  namespace    = "failed-package"

  signature_verification = {
    verify = false
  }

  values = {
    failed = {
      failDeployment = %t
      diagnosticValue = %q
    }
  }
}
`, packagePath, runtime.GOARCH, failDeployment, diagnosticValue)
}

func checkRecoveredFailedPackageState(initialDigest *string, recoveryGeneration *int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resourceState, ok := state.RootModule().Resources["uds_package.failed"]
		if !ok || resourceState.Primary == nil {
			return fmt.Errorf("expected recovered failed package in Terraform state")
		}
		if actual := resourceState.Primary.Attributes["namespace"]; actual != "failed-package" {
			return fmt.Errorf("expected Terraform namespace %q, got %q", "failed-package", actual)
		}
		if actual := resourceState.Primary.Attributes["metadata.digest"]; actual != *initialDigest {
			return fmt.Errorf("expected Terraform digest %q, got %q", *initialDigest, actual)
		}
		deployedPackage, err := readFailedPackageState()
		if err != nil {
			return err
		}
		terraformGeneration, err := strconv.Atoi(resourceState.Primary.Attributes["metadata.generation"])
		if err != nil {
			return fmt.Errorf("invalid Terraform metadata.generation %q: %w", resourceState.Primary.Attributes["metadata.generation"], err)
		}
		if terraformGeneration != deployedPackage.Generation {
			return fmt.Errorf("expected Terraform generation %d to match Zarf generation %d", terraformGeneration, deployedPackage.Generation)
		}
		*recoveryGeneration = deployedPackage.Generation
		if deployedPackage.NamespaceOverride != "failed-package" {
			return fmt.Errorf("expected package namespace override %q, got %q", "failed-package", deployedPackage.NamespaceOverride)
		}
		if deployedPackage.Digest != *initialDigest {
			return fmt.Errorf("expected digest %q, got %q", *initialDigest, deployedPackage.Digest)
		}
		if len(deployedPackage.DeployedComponents) != 1 || deployedPackage.DeployedComponents[0].Status != zarfState.ComponentStatusSucceeded {
			return fmt.Errorf("expected succeeded component status, got %#v", deployedPackage.DeployedComponents)
		}

		clientset, err := acceptanceKubernetesClient()
		if err != nil {
			return err
		}
		configMap, err := clientset.CoreV1().ConfigMaps("failed-package").Get(context.Background(), "failed-package", metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get recovered package configmap: %w", err)
		}
		if configMap.Data["status"] != "healthy" {
			return fmt.Errorf("expected recovered package to be healthy, got %#v", configMap.Data)
		}
		return nil
	}
}

func checkSubsequentPackageUpdate(recoveryGeneration *int, initialDigest *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resourceState := state.RootModule().Resources["uds_package.failed"]
		if resourceState == nil || resourceState.Primary == nil {
			return fmt.Errorf("expected package state after subsequent update")
		}
		deployedPackage, err := readFailedPackageState()
		if err != nil {
			return err
		}
		if resourceState.Primary.Attributes["namespace"] != "failed-package" {
			return fmt.Errorf("expected Terraform namespace %q, got %q", "failed-package", resourceState.Primary.Attributes["namespace"])
		}
		if resourceState.Primary.Attributes["metadata.status"] != "Succeeded" {
			return fmt.Errorf("expected Terraform status %q, got %q", "Succeeded", resourceState.Primary.Attributes["metadata.status"])
		}
		terraformGeneration, err := strconv.Atoi(resourceState.Primary.Attributes["metadata.generation"])
		if err != nil {
			return fmt.Errorf("invalid Terraform metadata.generation %q: %w", resourceState.Primary.Attributes["metadata.generation"], err)
		}
		if terraformGeneration != deployedPackage.Generation {
			return fmt.Errorf("expected Terraform generation %d to match Zarf generation %d", terraformGeneration, deployedPackage.Generation)
		}
		if deployedPackage.Generation <= *recoveryGeneration {
			return fmt.Errorf("expected subsequent Zarf generation greater than %d, got %d", *recoveryGeneration, deployedPackage.Generation)
		}
		if terraformGeneration <= *recoveryGeneration {
			return fmt.Errorf("expected subsequent Terraform generation greater than %d, got %d", *recoveryGeneration, terraformGeneration)
		}
		if deployedPackage.Digest != *initialDigest {
			return fmt.Errorf("expected subsequent digest %q, got %q", *initialDigest, deployedPackage.Digest)
		}
		if len(deployedPackage.DeployedComponents) != 1 || deployedPackage.DeployedComponents[0].Status != zarfState.ComponentStatusSucceeded {
			return fmt.Errorf("expected succeeded component status, got %#v", deployedPackage.DeployedComponents)
		}
		clientset, err := acceptanceKubernetesClient()
		if err != nil {
			return err
		}
		configMap, err := clientset.CoreV1().ConfigMaps("failed-package").Get(context.Background(), "failed-package", metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get subsequent package configmap: %w", err)
		}
		if configMap.Data["status"] != "healthy" || configMap.Annotations["diagnostic-value"] != "subsequent-update" {
			return fmt.Errorf("expected healthy subsequent package resources, got data=%#v annotations=%#v", configMap.Data, configMap.Annotations)
		}
		return nil
	}
}

func checkFailedPackageResourcesDestroyed(_ *terraform.State) error {
	clientset, err := acceptanceKubernetesClient()
	if err != nil {
		return err
	}

	_, err = clientset.CoreV1().ConfigMaps("failed-package").Get(context.Background(), "failed-package", metav1.GetOptions{})
	if err == nil {
		return fmt.Errorf("expected failed package ConfigMap to be deleted")
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to check failed package ConfigMap cleanup: %w", err)
	}

	deployedPackageRef := zarfState.DeployedPackage{Name: "failed-package", NamespaceOverride: "failed-package"}
	_, err = clientset.CoreV1().Secrets(zarfState.ZarfNamespaceName).Get(context.Background(), deployedPackageRef.GetSecretName(), metav1.GetOptions{})
	if err == nil {
		return fmt.Errorf("expected failed package state Secret to be deleted")
	}
	if !apierrors.IsNotFound(err) {
		return fmt.Errorf("failed to check failed package state Secret cleanup: %w", err)
	}

	return nil
}

func readFailedPackageState() (zarfState.DeployedPackage, error) {
	clientset, err := acceptanceKubernetesClient()
	if err != nil {
		return zarfState.DeployedPackage{}, err
	}
	c := &zarfCluster.Cluster{Clientset: clientset}
	deployedPackage, err := c.GetDeployedPackage(context.Background(), "failed-package", zarfState.WithPackageNamespaceOverride("failed-package"))
	if err != nil {
		return zarfState.DeployedPackage{}, fmt.Errorf("failed to get failed package deployment record: %w", err)
	}
	return *deployedPackage, nil
}

func acceptanceKubernetesClient() (*kubernetes.Clientset, error) {
	kubeconfigPath := os.Getenv("KUBECONFIG")
	if kubeconfigPath == "" {
		kubeconfigPath = clientcmd.RecommendedHomeFile
	}
	kubeClientConfig, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to build kubernetes config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}
	return clientset, nil
}

func testAccMultiplePackageResourcesConfig(t *testing.T) string {
	t.Helper()
	// terraform-plugin-testing runs Terraform from a temp directory, so file() requires
	// an absolute path. We resolve it here relative to the test package directory.
	pubKeyPath, err := filepath.Abs("dosgames.pub")
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf(`
resource "uds_package" "init" {
  source       = "oci://ghcr.io/zarf-dev/packages/init:%s"
  architecture = "%s"
  signature_verification = {
    keyless = {
      certificate_identity_regexp = "https://github\\.com/zarf-dev/zarf/\\.github/workflows/release\\.yml@refs/tags/v\\d+\\.\\d+\\.\\d+"
      certificate_oidc_issuer     = "https://token.actions.githubusercontent.com"
    }
  }
}

resource "uds_package" "dos_games" {
  depends_on   = [uds_package.init]
  source       = "oci://ghcr.io/zarf-dev/packages/dos-games:1.3.0"
  architecture = uds_package.init.architecture
  namespace    = "demo"
  signature_verification = {
    public_key = file("%s")
  }
}

# TODO: Add uds_package resource with local package reference
`, initPackageVersion, runtime.GOARCH, pubKeyPath)
}

func TestAccMultiplePackageResources(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccMultiplePackageResourcesConfig(t),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("uds_package.init", "id", "init"),
					resource.TestCheckResourceAttr("uds_package.init", "metadata.version", initPackageVersion),
					resource.TestCheckResourceAttr("uds_package.dos_games", "id", "demo:dos-games"),
					resource.TestCheckResourceAttrSet("uds_package.dos_games", "metadata.version"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}
