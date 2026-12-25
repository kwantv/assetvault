package asset

type Metadata struct {
	Format    string `json:"format"`
	Version   string `json:"version"`
	Generator string `json:"generator,omitempty"`

	SceneCount    int `json:"scene_count"`
	NodeCount     int `json:"node_count"`
	MeshCount     int `json:"mesh_count"`
	MaterialCount int `json:"material_count"`
	TextureCount  int `json:"texture_count"`

	BoundsMin  []float64 `json:"bounds_min,omitempty"`
	BoundsMax  []float64 `json:"bounds_max,omitempty"`
	Dimensions []float64 `json:"dimensions,omitempty"`

	MainFile string `json:"main_file,omitempty"`
}
