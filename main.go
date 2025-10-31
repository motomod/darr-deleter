package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	sonarrURL := os.Getenv("SONARR_URL")
	sonarrAPIKey := os.Getenv("SONARR_API_KEY")
	sonarrStoragePath := os.Getenv("SONARR_STORAGE_PATH")
	radarrURL := os.Getenv("RADARR_URL")
	radarrAPIKey := os.Getenv("RADARR_API_KEY")
	radarrStoragePath := os.Getenv("RADARR_STORAGE_PATH")

	// Initialize clients (can be nil if not configured)
	var sonarrClient *SonarrClient
	var radarrClient *RadarrClient

	if sonarrURL != "" && sonarrAPIKey != "" {
		sonarrClient = NewSonarrClient(sonarrURL, sonarrAPIKey)
		fmt.Println("✓ Sonarr client initialized")
	}

	if radarrURL != "" && radarrAPIKey != "" {
		radarrClient = NewRadarrClient(radarrURL, radarrAPIKey)
		fmt.Println("✓ Radarr client initialized")
	}

	if sonarrClient == nil && radarrClient == nil {
		fmt.Fprintln(os.Stderr, "Error: At least one of SONARR_URL/API_KEY or RADARR_URL/API_KEY must be configured")
		os.Exit(1)
	}

	// Validate storage paths based on which clients are configured
	if sonarrClient != nil && sonarrStoragePath == "" {
		fmt.Fprintln(os.Stderr, "Error: SONARR_STORAGE_PATH is required when Sonarr is configured")
		os.Exit(1)
	}
	if radarrClient != nil && radarrStoragePath == "" {
		fmt.Fprintln(os.Stderr, "Error: RADARR_STORAGE_PATH is required when Radarr is configured")
		os.Exit(1)
	}

	// Check if storage paths exist
	if sonarrClient != nil {
		if _, err := os.Stat(sonarrStoragePath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error: Sonarr storage path does not exist: %s\n", sonarrStoragePath)
			os.Exit(1)
		}
	}
	if radarrClient != nil {
		if _, err := os.Stat(radarrStoragePath); os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error: Radarr storage path does not exist: %s\n", radarrStoragePath)
			os.Exit(1)
		}
	}

	// Get managed paths
	fmt.Println("\nFetching managed series/movies from Sonarr/Radarr...")
	managedPaths, err := GetManagedPaths(sonarrClient, radarrClient)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d managed paths\n", len(managedPaths))

	// Find unmanaged directories for each storage path
	var allUnmanaged []string
	
	if sonarrClient != nil {
		fmt.Printf("\nScanning Sonarr storage directory: %s\n", sonarrStoragePath)
		unmanaged, err := FindUnmanagedDirectories(sonarrStoragePath, managedPaths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error scanning Sonarr storage: %v\n", err)
			os.Exit(1)
		}
		allUnmanaged = append(allUnmanaged, unmanaged...)
	}
	
	if radarrClient != nil {
		fmt.Printf("Scanning Radarr storage directory: %s\n", radarrStoragePath)
		unmanaged, err := FindUnmanagedDirectories(radarrStoragePath, managedPaths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error scanning Radarr storage: %v\n", err)
			os.Exit(1)
		}
		allUnmanaged = append(allUnmanaged, unmanaged...)
	}

	if len(allUnmanaged) == 0 {
		fmt.Println("\n✓ No unmanaged directories found. Everything is managed by Sonarr/Radarr.")
		return
	}

	// Display unmanaged directories
	fmt.Printf("\nFound %d unmanaged directory(ies):\n\n", len(allUnmanaged))
	for i, dir := range allUnmanaged {
		fmt.Printf("  %d. %s\n", i+1, dir)
	}

	// Prompt for deletion
	fmt.Print("\nDo you want to delete all these unmanaged directories? (yes/no): ")
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	response = strings.TrimSpace(strings.ToLower(response))
	if response != "yes" && response != "y" {
		fmt.Println("Deletion cancelled.")
		return
	}

	// Delete unmanaged directories
	fmt.Println("\nDeleting unmanaged directories...")
	var deleted, failed int

	for _, dir := range allUnmanaged {
		fmt.Printf("Deleting: %s\n", dir)
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ Failed to delete %s: %v\n", dir, err)
			failed++
		} else {
			fmt.Printf("  ✓ Deleted: %s\n", dir)
			deleted++
		}
	}

	fmt.Printf("\n✓ Deletion complete. Deleted: %d, Failed: %d\n", deleted, failed)
}

