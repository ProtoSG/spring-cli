package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const baseURL = "https://start.spring.io"

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 30 * time.Second}}
}

// --- Metadata types ---

type Metadata struct {
	BootVersion  VersionGroup      `json:"bootVersion"`
	Type         SelectGroup       `json:"type"`
	Language     SelectGroup       `json:"language"`
	Packaging    SelectGroup       `json:"packaging"`
	JavaVersion  SelectGroup       `json:"javaVersion"`
	GroupID      StringDefault     `json:"groupId"`
	ArtifactID   StringDefault     `json:"artifactId"`
	Name         StringDefault     `json:"name"`
	Description  StringDefault     `json:"description"`
	PackageName  StringDefault     `json:"packageName"`
	Version      StringDefault     `json:"version"`
	Dependencies DependenciesGroup `json:"dependencies"`
}

type VersionGroup struct {
	Default string          `json:"default"`
	Values  []SelectOption  `json:"values"`
}

type SelectGroup struct {
	Default string         `json:"default"`
	Values  []SelectOption `json:"values"`
}

type SelectOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type StringDefault struct {
	Default string `json:"default"`
}

type DependenciesGroup struct {
	Values []DependencyCategory `json:"values"`
}

type DependencyCategory struct {
	Name   string       `json:"name"`
	Values []Dependency `json:"values"`
}

type Dependency struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// FetchMetadata retrieves full project metadata from start.spring.io.
func (c *Client) FetchMetadata() (*Metadata, error) {
	req, err := http.NewRequest("GET", baseURL+"/metadata/client", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch metadata: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("metadata status %d", resp.StatusCode)
	}

	var meta Metadata
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, fmt.Errorf("decode metadata: %w", err)
	}
	return &meta, nil
}

// ProjectOptions holds all parameters to generate a project.
type ProjectOptions struct {
	Type        string
	Language    string
	BootVersion string
	GroupID     string
	ArtifactID  string
	Name        string
	Description string
	PackageName string
	Packaging   string
	JavaVersion string
	Deps        []string
	OutputDir   string
}

// GenerateProject downloads and extracts the generated zip into OutputDir.
func (c *Client) GenerateProject(opts ProjectOptions) error {
	params := url.Values{}
	params.Set("type", opts.Type)
	params.Set("language", opts.Language)
	params.Set("bootVersion", opts.BootVersion)
	params.Set("groupId", opts.GroupID)
	params.Set("artifactId", opts.ArtifactID)
	params.Set("name", opts.Name)
	params.Set("description", opts.Description)
	params.Set("packageName", opts.PackageName)
	params.Set("packaging", opts.Packaging)
	params.Set("javaVersion", opts.JavaVersion)
	if len(opts.Deps) > 0 {
		params.Set("dependencies", strings.Join(opts.Deps, ","))
	}

	reqURL := baseURL + "/starter.zip?" + params.Encode()
	resp, err := c.http.Get(reqURL)
	if err != nil {
		return fmt.Errorf("download project: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("generate failed (%d): %s", resp.StatusCode, string(body))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read zip: %w", err)
	}

	return extractZip(data, opts.OutputDir)
}

func extractZip(data []byte, destDir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	for _, f := range r.File {
		target := filepath.Join(destDir, f.Name)

		// Prevent zip-slip.
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("zip-slip detected: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(target, f.Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}

		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			out.Close()
			return err
		}

		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
