package embedder

import "fmt"

// ModelInfo contains metadata about an embedding model
type ModelInfo struct {
	Name       string // Config-friendly name (e.g., "multilingual-e5-small")
	HFRepo     string // HuggingFace repository (e.g., "intfloat/multilingual-e5-small")
	Dimensions int    // Output embedding dimensions
	MaxLength  int    // Maximum sequence length
}

// KnownModels is the registry of supported embedding models
var KnownModels = map[string]ModelInfo{
	"multilingual-e5-small": {
		Name:       "multilingual-e5-small",
		HFRepo:     "intfloat/multilingual-e5-small",
		Dimensions: 384,
		MaxLength:  512,
	},
	"multilingual-e5-base": {
		Name:       "multilingual-e5-base",
		HFRepo:     "intfloat/multilingual-e5-base",
		Dimensions: 768,
		MaxLength:  512,
	},
	"multilingual-e5-large": {
		Name:       "multilingual-e5-large",
		HFRepo:     "intfloat/multilingual-e5-large",
		Dimensions: 1024,
		MaxLength:  512,
	},
	// English-only variants (smaller/faster)
	"e5-small-v2": {
		Name:       "e5-small-v2",
		HFRepo:     "intfloat/e5-small-v2",
		Dimensions: 384,
		MaxLength:  512,
	},
	"e5-base-v2": {
		Name:       "e5-base-v2",
		HFRepo:     "intfloat/e5-base-v2",
		Dimensions: 768,
		MaxLength:  512,
	},
	"e5-large-v2": {
		Name:       "e5-large-v2",
		HFRepo:     "intfloat/e5-large-v2",
		Dimensions: 1024,
		MaxLength:  512,
	},
}

// GetModelInfo returns model info for a given model name
func GetModelInfo(name string) (ModelInfo, error) {
	info, ok := KnownModels[name]
	if !ok {
		return ModelInfo{}, fmt.Errorf("unknown model: %s (known models: multilingual-e5-small, multilingual-e5-base, multilingual-e5-large, e5-small-v2, e5-base-v2, e5-large-v2)", name)
	}
	return info, nil
}

// GetModelURLs returns the HuggingFace URLs for downloading model files
func (m ModelInfo) GetModelURLs() map[string]string {
	baseURL := fmt.Sprintf("https://huggingface.co/%s/resolve/main", m.HFRepo)
	return map[string]string{
		"model.onnx":              baseURL + "/onnx/model.onnx",
		"tokenizer.json":          baseURL + "/tokenizer.json",
		"config.json":             baseURL + "/config.json",
		"special_tokens_map.json": baseURL + "/special_tokens_map.json",
		"tokenizer_config.json":   baseURL + "/tokenizer_config.json",
	}
}

// GetModelDir returns the subdirectory name for storing model files
func (m ModelInfo) GetModelDir() string {
	return m.Name
}
