// Package fetcher provides functionality for fetching artifacts from OCI registries.
package fetcher

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content/file"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/oras-project/oras-go/v3/registry/remote/properties"
)

// FetchFromOCIRegistry fetches an artifact from an OCI registry and stores it in the specified working directory.
func FetchFromOCIRegistry(ctx context.Context, client remote.Client, workingDir string, ref properties.Reference, plainHTTP bool) error {
	log := logr.FromContextOrDiscard(ctx).V(4)

	fs, err := file.New(workingDir)
	if err != nil {
		return fmt.Errorf("failed to create file store: %w", err)
	}

	repository, err := remote.NewRepository(ref.Resource().String())
	if err != nil {
		return err
	}

	if client != nil {
		repository.Registry.Client = client
	}
	repository.Registry.PlainHTTP = plainHTTP

	desc, err := oras.Copy(ctx, repository, ref.GetReference(), fs, ref.GetReference(), oras.DefaultCopyOptions)
	if err != nil {
		return err
	}

	log.Info("fetched artifact from OCI registry",
		"reg", ref.Registry,
		"repo", ref.Repository,
		"tag", ref.GetReference(),
		"workingDir", workingDir,
		"digest", desc.Digest.String(),
		"mediaType", desc.MediaType,
	)

	return nil
}
