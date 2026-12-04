package genericregistryutils

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// ComputeManifestDigest returns the digest ("sha256:<hex>") of a manifest.
//
// The digest of a manifest is the sha256 of the exact bytes the registry serves.
// This is the same value as the "Docker-Content-Digest" header of the registry.
func ComputeManifestDigest(manifest []byte) (string, error) {
	if len(manifest) == 0 {
		return "", tracederrors.TracedErrorf("Unable to compute the digest of an empty manifest.")
	}

	sum := sha256.Sum256(manifest)

	return "sha256:" + hex.EncodeToString(sum[:]), nil
}
