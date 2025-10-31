package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type SonarrSeries struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"path"`
	RootFolderPath string `json:"rootFolderPath"`
}

type RadarrMovie struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"path"`
	RootFolderPath string `json:"rootFolderPath"`
}

type SonarrClient struct {
	BaseURL string
	APIKey  string
}

type RadarrClient struct {
	BaseURL string
	APIKey  string
}

func NewSonarrClient(baseURL, apiKey string) *SonarrClient {
	return &SonarrClient{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		APIKey:  apiKey,
	}
}

func NewRadarrClient(baseURL, apiKey string) *RadarrClient {
	return &RadarrClient{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		APIKey:  apiKey,
	}
}

func createHTTPClient() *http.Client {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			d := &net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}
			// Force IPv4 by using "tcp4" instead of "tcp"
			if network == "tcp" {
				network = "tcp4"
			}
			return d.DialContext(ctx, network, addr)
		},
	}
	
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

func (c *SonarrClient) GetSeries() ([]SonarrSeries, error) {
	apiURL := fmt.Sprintf("%s/api/v3/series?apikey=%s", c.BaseURL, url.QueryEscape(c.APIKey))
	
	client := createHTTPClient()
	
	// Retry logic for network issues
	var resp *http.Response
	var err error
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		resp, err = client.Get(apiURL)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			time.Sleep(time.Duration(i+1) * time.Second)
			continue
		}
		return nil, fmt.Errorf("failed to fetch series after %d attempts: %w (URL: %s)", maxRetries, err, apiURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("sonarr API returned status %d: %s", resp.StatusCode, string(body))
	}

	var series []SonarrSeries
	if err := json.NewDecoder(resp.Body).Decode(&series); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return series, nil
}

func (c *RadarrClient) GetMovies() ([]RadarrMovie, error) {
	apiURL := fmt.Sprintf("%s/api/v3/movie?apikey=%s", c.BaseURL, url.QueryEscape(c.APIKey))
	
	client := createHTTPClient()
	
	// Retry logic for network issues
	var resp *http.Response
	var err error
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		resp, err = client.Get(apiURL)
		if err == nil {
			break
		}
		if i < maxRetries-1 {
			time.Sleep(time.Duration(i+1) * time.Second)
			continue
		}
		return nil, fmt.Errorf("failed to fetch movies after %d attempts: %w (URL: %s)", maxRetries, err, apiURL)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("radarr API returned status %d: %s", resp.StatusCode, string(body))
	}

	var movies []RadarrMovie
	if err := json.NewDecoder(resp.Body).Decode(&movies); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return movies, nil
}

func GetManagedPaths(sonarrClient *SonarrClient, radarrClient *RadarrClient, storagePath string) (map[string]bool, error) {
	managedPaths := make(map[string]bool)

	// Get Sonarr series paths
	if sonarrClient != nil {
		series, err := sonarrClient.GetSeries()
		if err != nil {
			return nil, fmt.Errorf("failed to get sonarr series: %w", err)
		}
		for _, s := range series {
			if s.Path != "" {
				// Normalize path
				absPath, err := filepath.Abs(s.Path)
				if err == nil {
					managedPaths[absPath] = true
				}
			}
		}
	}

	// Get Radarr movie paths
	if radarrClient != nil {
		movies, err := radarrClient.GetMovies()
		if err != nil {
			return nil, fmt.Errorf("failed to get radarr movies: %w", err)
		}
		for _, m := range movies {
			if m.Path != "" {
				// Normalize path
				absPath, err := filepath.Abs(m.Path)
				if err == nil {
					managedPaths[absPath] = true
				}
			}
		}
	}

	return managedPaths, nil
}

func isManagedPath(dirPath string, managedPaths map[string]bool) bool {
	// Normalize the directory path
	dirPath = filepath.Clean(dirPath)
	
	// Check if the directory itself is managed
	if managedPaths[dirPath] {
		return true
	}
	
	// Check if the directory is within any managed path
	for managedPath := range managedPaths {
		managedPath = filepath.Clean(managedPath)
		rel, err := filepath.Rel(managedPath, dirPath)
		if err == nil {
			// If the relative path doesn't start with "..", it means dirPath is within managedPath
			if !strings.HasPrefix(rel, "..") && rel != "." {
				return true
			}
		}
	}
	
	return false
}

func FindUnmanagedDirectories(storagePath string, managedPaths map[string]bool) ([]string, error) {
	var unmanaged []string

	storageAbsPath, err := filepath.Abs(storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for storage: %w", err)
	}

	// Walk the storage directory
	err = filepath.Walk(storageAbsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip directories we can't access
			if os.IsPermission(err) {
				return filepath.SkipDir
			}
			return nil
		}

		// Only check directories
		if !info.IsDir() {
			return nil
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return nil
		}

		// Skip the root storage path itself
		if absPath == storageAbsPath {
			return nil
		}

		// Check if this directory is managed (either directly or as a subdirectory of a managed path)
		if !isManagedPath(absPath, managedPaths) {
			// Check if the parent directory is also unmanaged
			// If parent is unmanaged, we'll catch it separately, so skip children
			parent := filepath.Dir(absPath)
			if parent != storageAbsPath && !isManagedPath(parent, managedPaths) {
				// Parent is also unmanaged, so we'll catch it separately - skip children
				return filepath.SkipDir
			}
			// This is a top-level unmanaged directory
			unmanaged = append(unmanaged, absPath)
			// Skip children since we're deleting this directory
			return filepath.SkipDir
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk storage directory: %w", err)
	}

	return unmanaged, nil
}

