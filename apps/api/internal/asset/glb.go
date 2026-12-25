package asset

import (
	"encoding/binary"
	"fmt"
	"io"
)

const maxGLBJSONSize = 16 << 20 // 16 MiB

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

	return parseGLTFDocument(jsonData, "glb", "")
}
