package testhelpers

import (
	"testing"

	"github.com/logicorg/cuestomize/pkg/oci"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3/registry/remote"
)

// PushDirectoryToOCIRegistryT is a test helper that pushes the contents of a directory to an OCI registry.
func PushDirectoryToOCIRegistryT(t *testing.T, reference, rootDirectory, artifactType, tag string, client remote.Client, plainHTTP bool) ocispec.Descriptor {
	t.Helper()

	descriptor, err := oci.PushDirectoryToOCIRegistry(t.Context(), reference, rootDirectory, artifactType, tag, client, plainHTTP)
	if err != nil {
		t.Fatalf("Failed to push directory to OCI registry: %v", err)
	}

	return descriptor
}
