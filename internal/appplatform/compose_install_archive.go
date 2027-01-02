package appplatform

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

type composeArchiveImage struct {
	Config   string
	RepoTags []string
	Layers   []string
}

// stageComposeImageArchive copies the exact local artifact, then rewrites its
// Docker-save tags to digest-specific names so loading it cannot replace other
// applications' mutable tags. No Docker mutation occurs during preview.
func stageComposeImageArchive(source, staging string, refs map[string]string) (string, string, map[string]ComposeImageIdentity, error) {
	fd, err := unix.Open(source, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", "", nil, err
	}
	input := os.NewFile(uintptr(fd), source)
	defer input.Close()
	info, err := input.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", "", nil, fmt.Errorf("image archive must be a regular file")
	}
	rawPath := filepath.Join(staging, "offline-original.tar")
	raw, err := os.OpenFile(rawPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", "", nil, err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(raw, hash), input)
	closeErr := raw.Close()
	if copyErr != nil {
		return "", "", nil, copyErr
	}
	if closeErr != nil {
		return "", "", nil, closeErr
	}
	archiveSHA := hex.EncodeToString(hash.Sum(nil))
	f, err := os.Open(rawPath)
	if err != nil {
		return "", "", nil, err
	}
	defer f.Close()
	var reader io.Reader = f
	magic := make([]byte, 2)
	if _, err := io.ReadFull(f, magic); err != nil {
		return "", "", nil, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", "", nil, err
	}
	if magic[0] == 0x1f && magic[1] == 0x8b {
		z, err := gzip.NewReader(f)
		if err != nil {
			return "", "", nil, err
		}
		defer z.Close()
		reader = z
	}
	dest := filepath.Join(staging, "offline-verified.tar")
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", "", nil, err
	}
	defer out.Close()
	tw := tar.NewWriter(out)
	defer tw.Close()
	tr := tar.NewReader(reader)
	digests := map[string]string{}
	var manifest []composeArchiveImage
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", "", nil, err
		}
		name := path.Clean(h.Name)
		if name == "." || strings.HasPrefix(name, "../") || path.IsAbs(name) {
			return "", "", nil, fmt.Errorf("invalid image archive path")
		}
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if h.Typeflag != tar.TypeReg {
			return "", "", nil, fmt.Errorf("unsupported image archive entry %s", name)
		}
		if _, exists := digests[name]; exists {
			return "", "", nil, fmt.Errorf("duplicate image archive entry")
		}
		if name == "manifest.json" {
			if manifest != nil || h.Size > 4<<20 {
				return "", "", nil, fmt.Errorf("invalid image archive manifest")
			}
			if err := json.NewDecoder(tr).Decode(&manifest); err != nil {
				return "", "", nil, err
			}
			digests[name] = ""
			continue
		}
		if name == "repositories" || name == "index.json" || name == "oci-layout" {
			digests[name] = ""
			continue
		}
		h.Name = name
		if err := tw.WriteHeader(h); err != nil {
			return "", "", nil, err
		}
		sum := sha256.New()
		if _, err := io.Copy(io.MultiWriter(tw, sum), tr); err != nil {
			return "", "", nil, err
		}
		digests[name] = "sha256:" + hex.EncodeToString(sum.Sum(nil))
	}
	if len(manifest) == 0 {
		return "", "", nil, fmt.Errorf("missing Docker image archive manifest")
	}
	byRef := map[string]ComposeImageIdentity{}
	for i := range manifest {
		image := &manifest[i]
		id := digests[path.Clean(image.Config)]
		if id == "" || len(image.RepoTags) == 0 {
			return "", "", nil, fmt.Errorf("invalid Docker image config or tags")
		}
		for _, layer := range image.Layers {
			if digests[path.Clean(layer)] == "" {
				return "", "", nil, fmt.Errorf("missing image layer")
			}
		}
		local := "nexvia-local/image:offline-" + strings.TrimPrefix(id, "sha256:")
		for _, ref := range image.RepoTags {
			if _, exists := byRef[ref]; exists {
				return "", "", nil, fmt.Errorf("duplicate image tag %s", ref)
			}
			byRef[ref] = ComposeImageIdentity{SourceRef: ref, LocalRef: local, ImageID: id}
		}
		image.RepoTags = []string{local}
	}
	identities := map[string]ComposeImageIdentity{}
	used := map[string]bool{}
	for name, ref := range refs {
		image, ok := byRef[ref]
		if !ok {
			return "", "", nil, fmt.Errorf("offline archive missing service image %s", ref)
		}
		identities[name] = image
		used[image.LocalRef] = true
	}
	for _, image := range manifest {
		if !used[image.RepoTags[0]] {
			return "", "", nil, fmt.Errorf("archive contains unrelated image")
		}
	}
	payload, err := json.Marshal(manifest)
	if err != nil {
		return "", "", nil, err
	}
	if err := tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0o600, Size: int64(len(payload)), Typeflag: tar.TypeReg}); err != nil {
		return "", "", nil, err
	}
	if _, err := tw.Write(payload); err != nil {
		return "", "", nil, err
	}
	if err := tw.Close(); err != nil {
		return "", "", nil, err
	}
	if err := out.Close(); err != nil {
		return "", "", nil, err
	}
	return dest, archiveSHA, identities, nil
}
