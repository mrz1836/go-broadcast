//go:build mage

// Magefile for go-broadcast specific tasks
package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/magefile/mage/sh"
)

// Commander interface allows for dependency injection in tests
type Commander interface {
	RunV(cmd string, args ...string) error
}

// ShCommander wraps sh.RunV for production use
type ShCommander struct{}

// RunV implements Commander interface
func (s ShCommander) RunV(cmd string, args ...string) error {
	return sh.RunV(cmd, args...)
}

// CommanderManager manages the current commander instance
type CommanderManager struct {
	mu        sync.RWMutex
	commander Commander
	once      sync.Once
}

// defaultManager is the package-level manager
var defaultManager = &CommanderManager{} //nolint:gochecknoglobals // Required for mage pattern

// initCommander initializes the default commander
func (cm *CommanderManager) initCommander() {
	cm.once.Do(func() {
		cm.commander = ShCommander{}
	})
}

// setCommander allows setting the commander for testing
func setCommander(c Commander) {
	defaultManager.mu.Lock()
	defer defaultManager.mu.Unlock()
	defaultManager.commander = c
}

// getCommander returns the current commander
func getCommander() Commander {
	defaultManager.mu.RLock()
	defer defaultManager.mu.RUnlock()

	if defaultManager.commander == nil {
		defaultManager.mu.RUnlock()
		defaultManager.initCommander()
		defaultManager.mu.RLock()
	}

	return defaultManager.commander
}

// BenchHeavy runs intensive benchmarks excluded from CI
// This may take 10-30 minutes and includes:
// - Worker pool stress tests (1000+ concurrent tasks)
// - Large directory sync simulations
// - Memory efficiency tests with large datasets
// - Real-world scenario simulations
func BenchHeavy() error {
	return getCommander().RunV("go", "test", "-bench=.", "-benchmem",
		"-tags=bench_heavy", "-benchtime=1s", "-timeout=60m", "./...")
}

// BenchAll runs all benchmarks including heavy ones
// This may take 30-60 minutes total
func BenchAll() error {
	// Run default benchmarks first
	if err := getCommander().RunV("go", "test", "-bench=.", "-benchmem",
		"-benchtime=100ms", "-timeout=20m", "./..."); err != nil {
		return fmt.Errorf("quick benchmarks failed: %w", err)
	}

	// Then run heavy benchmarks
	return BenchHeavy()
}

// BenchQuick runs only the quick benchmarks (same as magex bench)
func BenchQuick() error {
	return getCommander().RunV("go", "test", "-bench=.", "-benchmem",
		"-benchtime=100ms", "-timeout=20m", "./...")
}

// TestQuick runs fast unit tests excluding performance tests
func TestQuick() error {
	return getCommander().RunV("go", "test", "-short", "./...")
}

// TestPerf runs performance regression tests with build tag
// These tests are excluded from regular runs due to long execution time
func TestPerf() error {
	return getCommander().RunV("go", "test", "-tags=performance", "-timeout=30m", "./test/integration")
}

// TestAll runs all tests including performance tests
func TestAll() error {
	if err := TestQuick(); err != nil {
		return fmt.Errorf("quick tests failed: %w", err)
	}
	return TestPerf()
}

// UpdateToolVersions checks and updates pinned tool versions and container images.
// It checks the latest versions of all tools pinned in the .github/env/ files
// (00-*, 10-*, 20-*; files prefixed with 90- and 99- are excluded) and updates
// them if newer versions are available, together with the release-binary
// SHA-256 pins that must move with them. Container images pinned as
// <image>:<tag>@sha256:<digest> (MAGE_X_POSTGRES_IMAGE, REDIS_IMAGE, and the
// busybox placeholder in workflows) move to the newest tag of their track, and
// every copy of a changed pin across the .github/ tree is rewritten with it.
//
// By default, runs in dry-run mode (no changes).
// Set UPDATE_VERSIONS=true environment variable to apply updates.
//
// Major version upgrades (e.g., v1.x.x to v2.x.x, postgres 18 to 19) are skipped by default.
// Set ALLOW_MAJOR_UPGRADES=true to include major version upgrades.
//
// An image tag that was re-pushed (same tag, new digest) gets the new digest.
// Set REFRESH_IMAGE_DIGESTS=false to keep pinned digests until the tag changes.
//
// Set UPDATE_VERSIONS_REPO=<path> to update another repository's .github/
// tree instead of the current directory.
//
// Usage:
//
//	magex updateToolVersions              # Dry run (no changes)
//	UPDATE_VERSIONS=true magex updateToolVersions  # Apply minor/patch updates only
//	UPDATE_VERSIONS=true ALLOW_MAJOR_UPGRADES=true magex updateToolVersions  # Apply all updates
//	UPDATE_VERSIONS_REPO=../other-repo magex updateToolVersions  # Dry run against another repository
//
// The command includes rate limiting (2s delay between checks) to avoid
// GitHub API rate limits and will use gh CLI if available for higher limits.
func UpdateToolVersions() error {
	return RunVersionUpdateWithOptions(VersionUpdateOptionsFromEnv(os.Getenv))
}
