package embedder

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// DownloadModelFiles downloads model files from Hugging Face if they don't exist
// modelDir is the base models directory, modelName is used to look up URLs
func DownloadModelFiles(modelDir, modelName string) error {
	// Get model info from registry
	modelInfo, err := GetModelInfo(modelName)
	if err != nil {
		return err
	}

	// Model files go in a subdirectory named after the model
	modelPath := filepath.Join(modelDir, modelInfo.GetModelDir())
	fmt.Fprintf(os.Stderr, "[INFO] Checking model files in %s...\n", modelPath)

	// Create models directory if it doesn't exist
	if err := os.MkdirAll(modelPath, 0755); err != nil {
		return fmt.Errorf("failed to create models directory: %w", err)
	}

	files := modelInfo.GetModelURLs()

	needsDownload := false
	for filename := range files {
		path := filepath.Join(modelPath, filename)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			needsDownload = true
			break
		}
	}

	if !needsDownload {
		fmt.Fprintf(os.Stderr, "[INFO] All model files found, skipping download\n")
		return nil
	}

	fmt.Fprintf(os.Stderr, "[INFO] Downloading %s from Hugging Face...\n", modelName)
	fmt.Fprintf(os.Stderr, "[INFO] This is a one-time download, please wait...\n")

	for filename, url := range files {
		path := filepath.Join(modelPath, filename)

		// Skip if file already exists
		if _, err := os.Stat(path); err == nil {
			fmt.Fprintf(os.Stderr, "[INFO] File already exists: %s\n", filename)
			continue
		}

		fmt.Fprintf(os.Stderr, "[INFO] Downloading %s...\n", filename)
		if err := downloadFile(path, url); err != nil {
			return fmt.Errorf("failed to download %s: %w", filename, err)
		}
		fmt.Fprintf(os.Stderr, "[INFO] Downloaded %s\n", filename)
	}

	fmt.Fprintf(os.Stderr, "[INFO] Model download complete!\n")
	return nil
}

// GetModelPath returns the full path to the model.onnx file for a given model
func GetModelPath(modelDir, modelName string) (string, error) {
	modelInfo, err := GetModelInfo(modelName)
	if err != nil {
		return "", err
	}
	return filepath.Join(modelDir, modelInfo.GetModelDir(), "model.onnx"), nil
}

// downloadFile downloads a file from URL to destination with progress
func downloadFile(filepath string, url string) error {
	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	// Get the data
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check server response
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// Writer with progress
	size := resp.ContentLength
	downloaded := int64(0)
	buf := make([]byte, 32*1024) // 32KB buffer

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			_, writeErr := out.Write(buf[:n])
			if writeErr != nil {
				return writeErr
			}
			downloaded += int64(n)

			// Print progress every 10MB
			if size > 0 && downloaded%(10*1024*1024) == 0 {
				progress := float64(downloaded) / float64(size) * 100
				fmt.Fprintf(os.Stderr, "  Progress: %.1f%% (%d MB / %d MB)\r",
					progress, downloaded/(1024*1024), size/(1024*1024))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}

	if size > 0 {
		fmt.Fprintf(os.Stderr, "  Progress: 100.0%% (%d MB / %d MB)\n",
			size/(1024*1024), size/(1024*1024))
	}

	return nil
}
