package asset

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strings"
)

const (
	maxGLTFJSONSize          = 16 << 20  // 16 MiB cap on the JSON document
	maxPackageSize    uint64 = 500 << 20 // 500 MiB cap on uncompressed
	maxPackageEntries        = 1000      // max files in the zip
)

type gltfDocument struct {
	Asset struct {
		Version   string `json:"version"`
		Generator string `json:"generator"`
	} `json:"asset"`

	Scenes    []json.RawMessage `json:"scenes"`
	Nodes     []json.RawMessage `json:"nodes"`
	Materials []json.RawMessage `json:"materials"`
	Textures  []json.RawMessage `json:"textures"`

	Meshes []struct {
		Primitives []struct {
			Attributes map[string]int `json:"attributes"`
		} `json:"primitives"`
	} `json:"meshes"`

	Accessors []struct {
		Min []float64 `json:"min"`
		Max []float64 `json:"max"`
	} `json:"accessors"`

	Buffers []struct {
		URI string `json:"uri"`
	} `json:"buffers"`

	Images []struct {
		URI string `json:"uri"`
	} `json:"images"`
}

func parseGLTFDocument(data []byte, format, mainFile string) (Metadata, error) {
	var doc gltfDocument

	if err := json.Unmarshal(data, &doc); err != nil {
		return Metadata{}, fmt.Errorf("parse glTF document: %w", err)
	}

	if doc.Asset.Version != "2.0" {
		return Metadata{}, fmt.Errorf("unsupported glTF version")
	}

	metadata := Metadata{
		Format:        format,
		Version:       doc.Asset.Version,
		Generator:     doc.Asset.Generator,
		MainFile:      mainFile,
		SceneCount:    len(doc.Scenes),
		NodeCount:     len(doc.Nodes),
		MeshCount:     len(doc.Meshes),
		MaterialCount: len(doc.Materials),
		TextureCount:  len(doc.Textures),
	}

	for _, mesh := range doc.Meshes {
		for _, primitive := range mesh.Primitives {
			index, ok := primitive.Attributes["POSITION"]
			if !ok {
				continue
			}

			if index < 0 || index >= len(doc.Accessors) {
				return Metadata{}, fmt.Errorf("invalid POSITION accessor")
			}

			accessor := doc.Accessors[index]
			if len(accessor.Min) != 3 || len(accessor.Max) != 3 {
				return Metadata{}, fmt.Errorf("invalid POSITION accessor bounds")
			}

			if metadata.BoundsMin == nil {
				metadata.BoundsMin = append([]float64(nil), accessor.Min...)
				metadata.BoundsMax = append([]float64(nil), accessor.Max...)
				continue
			}

			for i := range 3 {
				if accessor.Min[i] < metadata.BoundsMin[i] {
					metadata.BoundsMin[i] = accessor.Min[i]
				}
				if accessor.Max[i] > metadata.BoundsMax[i] {
					metadata.BoundsMax[i] = accessor.Max[i]
				}
			}
		}
	}

	if metadata.BoundsMin != nil {
		metadata.Dimensions = make([]float64, 3)

		for i := range 3 {
			if metadata.BoundsMin[i] > metadata.BoundsMax[i] {
				return Metadata{}, fmt.Errorf("invalid POSITION accessor bounds")
			}

			metadata.Dimensions[i] = metadata.BoundsMax[i] - metadata.BoundsMin[i]
		}
	}

	return metadata, nil
}

func parseGLTF(r io.Reader, size int64) (Metadata, error) {
	if size <= 0 || size > maxGLTFJSONSize {
		return Metadata{}, fmt.Errorf("invalid glTF document size")
	}

	data, err := io.ReadAll(io.LimitReader(r, maxGLTFJSONSize+1))
	if err != nil {
		return Metadata{}, fmt.Errorf("read glTF document: %w", err)
	}
	if int64(len(data)) != size {
		return Metadata{}, fmt.Errorf("invalid glTF document size")
	}

	var doc gltfDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return Metadata{}, fmt.Errorf("parse glTF document: %w", err)
	}

	for _, buffer := range doc.Buffers {
		if err := validateEmbeddedURI(buffer.URI); err != nil {
			return Metadata{}, err
		}
	}

	for _, image := range doc.Images {
		if image.URI != "" {
			if err := validateEmbeddedURI(image.URI); err != nil {
				return Metadata{}, err
			}
		}
	}

	return parseGLTFDocument(data, "gltf", "")
}

func validateEmbeddedURI(uri string) error {
	if !strings.HasPrefix(strings.ToLower(uri), "data:") ||
		!strings.Contains(uri, ",") {
		return fmt.Errorf("standalone glTF must use embedded resources")
	}

	return nil
}

func parseGLTFZip(r io.ReaderAt, size int64) (Metadata, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return Metadata{}, fmt.Errorf("read glTF package: %w", err)
	}

	if len(zr.File) == 0 || len(zr.File) > maxPackageEntries {
		return Metadata{}, fmt.Errorf("invalid package entry count")
	}

	files := make(map[string]*zip.File)
	seen := make(map[string]bool)
	var mainFile string
	var totalSize uint64

	for _, file := range zr.File {
		name := file.Name
		isDir := strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")

		if name == "" ||
			strings.Contains(name, "\\") ||
			strings.HasPrefix(name, "/") ||
			path.Clean(name) != name ||
			name == ".." ||
			strings.HasPrefix(name, "../") ||
			strings.Contains(strings.Split(name, "/")[0], ":") {
			return Metadata{}, fmt.Errorf("invalid package path")
		}

		if seen[name] {
			return Metadata{}, fmt.Errorf("duplicate package entry")
		}
		seen[name] = true

		mode := file.Mode()
		if mode&os.ModeSymlink != 0 ||
			(mode.Type() != 0 && !mode.IsRegular() && !mode.IsDir()) {
			return Metadata{}, fmt.Errorf("unsupported package entry type")
		}

		if isDir {
			continue
		}

		if file.UncompressedSize64 > maxPackageSize-totalSize {
			return Metadata{}, fmt.Errorf("package exceeds extracted size limit")
		}
		totalSize += file.UncompressedSize64

		files[name] = file

		if strings.EqualFold(path.Ext(name), ".gltf") {
			if mainFile != "" {
				return Metadata{}, fmt.Errorf("package must contain exactly one glTF document")
			}
			mainFile = name
		}

		// Read each entry to verify decompression and CRC before accepting it.
		src, err := file.Open()
		if err != nil {
			return Metadata{}, fmt.Errorf("open package entry: %w", err)
		}

		n, readErr := io.Copy(
			io.Discard,
			io.LimitReader(src, int64(file.UncompressedSize64)+1),
		)
		closeErr := src.Close()

		if readErr != nil {
			return Metadata{}, fmt.Errorf("invalid package entry: %w", readErr)
		}
		if closeErr != nil {
			return Metadata{}, fmt.Errorf("close package entry: %w", closeErr)
		}
		if uint64(n) != file.UncompressedSize64 {
			return Metadata{}, fmt.Errorf("invalid package entry size")
		}
	}

	if mainFile == "" {
		return Metadata{}, fmt.Errorf("package does not contain a glTF document")
	}

	main := files[mainFile]
	if main.UncompressedSize64 > maxGLTFJSONSize {
		return Metadata{}, fmt.Errorf("glTF document exceeds size limit")
	}

	src, err := main.Open()
	if err != nil {
		return Metadata{}, fmt.Errorf("open glTF document: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxGLTFJSONSize+1))
	if err != nil {
		return Metadata{}, fmt.Errorf("read glTF document: %w", err)
	}
	if len(data) > maxGLTFJSONSize {
		return Metadata{}, fmt.Errorf("glTF document exceeds size limit")
	}

	var doc gltfDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return Metadata{}, fmt.Errorf("parse glTF document: %w", err)
	}

	for _, buffer := range doc.Buffers {
		if err := validatePackageURI(mainFile, buffer.URI, files); err != nil {
			return Metadata{}, err
		}
	}
	for _, image := range doc.Images {
		if image.URI != "" {
			if err := validatePackageURI(mainFile, image.URI, files); err != nil {
				return Metadata{}, err
			}
		}
	}

	return parseGLTFDocument(data, "gltf", mainFile)
}

func validatePackageURI(mainFile, uri string, files map[string]*zip.File) error {
	if strings.HasPrefix(strings.ToLower(uri), "data:") {
		return nil
	}

	u, err := url.Parse(uri)
	if err != nil ||
		u.Scheme != "" ||
		u.Host != "" ||
		u.RawQuery != "" ||
		u.Fragment != "" ||
		u.Path == "" ||
		strings.HasPrefix(uri, "/") ||
		strings.Contains(uri, "\\") {
		return fmt.Errorf("invalid glTF resource URI")
	}

	name := path.Clean(path.Join(path.Dir(mainFile), u.Path))
	if name == ".." || strings.HasPrefix(name, "../") || path.IsAbs(name) {
		return fmt.Errorf("glTF resource is outside the package")
	}

	if _, ok := files[name]; !ok {
		return fmt.Errorf("glTF package is missing resource: %s", name)
	}

	return nil
}
