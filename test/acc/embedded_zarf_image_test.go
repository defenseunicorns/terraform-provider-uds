// Copyright 2026 Defense Unicorns
// SPDX-License-Identifier: AGPL-3.0-or-later OR LicenseRef-Defense-Unicorns-Commercial

package acc

import (
	"archive/tar"
	"bytes"
	"database/sql"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	_ "modernc.org/sqlite" // Register the pure-Go SQLite driver.
)

func writeRPMFixtureImage(t *testing.T, imagePath string) {
	t.Helper()

	// go-rpmdb accepts a legacy header in Packages.blob: two big-endian
	// lengths (index entry count and data size), the index, then the data.
	const rpmStringType = 6
	tags := [...]struct {
		id    uint32
		value string
	}{
		{1000, "uds-sbom-fixture"}, // RPMTAG_NAME
		{1001, "1.0"},              // RPMTAG_VERSION
		{1002, "1"},                // RPMTAG_RELEASE
		{1022, "noarch"},           // RPMTAG_ARCH
	}
	header := binary.BigEndian.AppendUint32(nil, uint32(len(tags)))
	header = binary.BigEndian.AppendUint32(header, 0) // Filled with the data size below.
	var data []byte
	for _, tag := range tags {
		header = binary.BigEndian.AppendUint32(header, tag.id)
		header = binary.BigEndian.AppendUint32(header, rpmStringType)
		header = binary.BigEndian.AppendUint32(header, uint32(len(data))) // Offset within data.
		header = binary.BigEndian.AppendUint32(header, 1)                 // One string.
		data = append(data, tag.value...)
		data = append(data, 0)
	}
	binary.BigEndian.PutUint32(header[4:8], uint32(len(data)))
	header = append(header, data...)

	dbPath := filepath.Join(t.TempDir(), "rpmdb.sqlite")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open fixture RPM database: %v", err)
	}
	_, err = db.ExecContext(t.Context(), `CREATE TABLE Packages (hnum INTEGER PRIMARY KEY, blob BLOB NOT NULL)`)
	if err == nil {
		_, err = db.ExecContext(t.Context(), `INSERT INTO Packages (blob) VALUES (?)`, header)
	}
	if err := errors.Join(err, db.Close()); err != nil {
		t.Fatalf("write fixture RPM database: %v", err)
	}
	dbBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatalf("read fixture RPM database: %v", err)
	}

	var layerTar bytes.Buffer
	tw := tar.NewWriter(&layerTar)
	if err := tw.WriteHeader(&tar.Header{
		Name: "var/lib/rpm/rpmdb.sqlite",
		Mode: 0o644,
		Size: int64(len(dbBytes)),
	}); err != nil {
		t.Fatalf("write fixture layer header: %v", err)
	}
	if _, err := tw.Write(dbBytes); err != nil {
		t.Fatalf("write fixture layer data: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("finish fixture layer tar: %v", err)
	}
	layer, err := tarball.LayerFromOpener(func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(layerTar.Bytes())), nil
	})
	if err != nil {
		t.Fatalf("build fixture image layer: %v", err)
	}
	base, err := mutate.ConfigFile(empty.Image, &v1.ConfigFile{OS: "linux", Architecture: runtime.GOARCH})
	if err != nil {
		t.Fatalf("set fixture image platform: %v", err)
	}
	img, err := mutate.AppendLayers(base, layer)
	if err != nil {
		t.Fatalf("append fixture image layer: %v", err)
	}
	ref := name.MustParseReference("fixture.invalid/uds-sbom-fixture:1.0")
	if err := tarball.WriteToFile(imagePath, ref, img); err != nil {
		t.Fatalf("write fixture image archive: %v", err)
	}
}
