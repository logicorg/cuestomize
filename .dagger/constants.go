package main

import "dagger/cuestomize/internal/dagger"

// Note: when updating these constants, also update renovate.json5
// as they are updated in there through regexes.
const (
	// GolangImage is the Golang base image
	GolangImage = "golang:1.27.4-trixie@sha256:f18c3d73a184fb0582828510722e723b63a93f7188d11dd223d9be6f6880e65d"
	// RegistryImage is image for local container registry
	RegistryImage = "registry:3.1.2@sha256:82f6ff4a7f982960c8aa51617fea3aabc485df6e55cce80d22deb1de36f1bc3c"
	// KustomizeImage is the Kustomize image
	KustomizeImage = "registry.k8s.io/kustomize/kustomize:v5.8.3"
	// GolangciLintImage is the GolangCI-Lint image used by default
	GolangciLintImage = "golangci/golangci-lint:v2.15.0-alpine@sha256:2ba875b990f1d8501ad4ec19be1ea0701e316ec3a4b764f7b129f62f01318bbf"
	// GitImage is the image used for Git operations in Dagger
	GitImage = "alpine/git:v2.54.1"

	// CuelangVersion is the version of Cuelang
	CuelangVersion = "v0.18.0"
)

const (
	// GolangciLintImageFmt is the format for the GolangCI-Lint image. It accepts the version as a string
	GolangciLintImageFmt = "golangci/golangci-lint:%s-alpine"
)

var (
	DefaultExcludedOpts = dagger.ContainerWithDirectoryOpts{
		Exclude: []string{
			".go-version", "README.md",
			".vscode", ".dagger", "docs",
		},
		Gitignore: true,
	}
)
