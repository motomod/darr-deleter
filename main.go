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
	radarrURL := os.Getenv("RADARR_URL")
	radarrAPIKey := os.Getenv("RADARR_API_KEY")
	storagePath := os.Getenv("STORAGE_PATH")

	// Validate required configuration
	if storagePath == "" {
		fmt.Fprintln(os.Stderr, "Error: STORAGE_PATH is required")
		os.Exit(1)
	}

	// Check if storage path exists
	if _, err := os.Stat(storagePath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: Storage path does not exist: %s\n", storagePath)
		os.Exit(1)
	}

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

	// Get managed paths
	fmt.Println("\nFetching managed series/movies from Sonarr/Radarr...")
	managedPaths, err := GetManagedPaths(sonarrClient, radarrClient, storagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d managed paths\n", len(managedPaths))

	// Find unmanaged directories
	fmt.Println("\nScanning storage directory for unmanaged folders...")
	unmanaged, err := FindUnmanagedDirectories(storagePath, managedPaths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(unmanaged) == 0 {
		fmt.Println("\n✓ No unmanaged directories found. Everything is managed by Sonarr/Radarr.")
		return
	}

	// Display unmanaged directories
	fmt.Printf("\nFound %d unmanaged directory(ies):\n\n", len(unmanaged))
	for i, dir := range unmanaged {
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

	for _, dir := range unmanaged {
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

