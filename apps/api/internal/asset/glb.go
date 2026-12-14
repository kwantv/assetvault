package asset

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

const maxGLBJSONSize = 16 << 20

func parseGLB(r io.Reader, size int64) (Metadata, error) {
	header := make([]byte, 12)
	if _, err := io.ReadFull(r, header); err != nil {
		return Metadata{}, fmt.Errorf("read GLB header: %w", err)
	}

	if string(header[:4]) != "glTF" ||
		binary.LittleEndian.Uint32(header[4:8]) != 2 ||
		int64(binary.LittleEndian.Uint32(header[8:12])) != size {
		return Metadata{}, fmt.Errorf("invalid GLB header")
	}

	chunkHeader := make([]byte, 8)
	if _, err := io.ReadFull(r, chunkHeader); err != nil {
		return Metadata{}, fmt.Errorf("read GLB JSON chunk header: %w", err)
	}

	chunkSize := binary.LittleEndian.Uint32(chunkHeader[:4])
	chunkType := binary.LittleEndian.Uint32(chunkHeader[4:8])

	if chunkType != 0x4E4F534A || chunkSize == 0 || chunkSize > maxGLBJSONSize || int64(chunkSize) > size-20 {
		return Metadata{}, fmt.Errorf("invalid GLB JSON chunk")
	}

	jsonData := make([]byte, chunkSize)
	if _, err := io.ReadFull(r, jsonData); err != nil {
		return Metadata{}, fmt.Errorf("read GLB JSON chunk: %w", err)
	}

	var doc struct {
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
	}

	if err := json.Unmarshal(jsonData, &doc); err != nil {
		return Metadata{}, fmt.Errorf("parse GLB JSON: %w", err)
	}

	if doc.Asset.Version != "2.0" {
		return Metadata{}, fmt.Errorf("unsupported glTF version")
	}

	metadata := Metadata{
		Format:        "glb",
		Version:       doc.Asset.Version,
		Generator:     doc.Asset.Generator,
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
