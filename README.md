# Sonarr/Radarr Deleter

A Go program that connects to Sonarr and/or Radarr instances to identify and optionally delete unmanaged media directories.

## Features

- Connects to Sonarr API to fetch all managed series
- Connects to Radarr API to fetch all managed movies
- Scans the storage directory and compares with managed paths
- Lists all unmanaged directories
- Prompts user for confirmation before deletion
- Supports both Sonarr and Radarr (can use one or both)

## Setup

1. Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and fill in your API details:
   ```
   SONARR_URL=http://localhost:8989
   SONARR_API_KEY=your_actual_sonarr_api_key
   
   RADARR_URL=http://localhost:7878
   RADARR_API_KEY=your_actual_radarr_api_key
   
   STORAGE_PATH=/path/to/your/media/storage
   ```

   Note: You only need to configure the services you use. If you only use Sonarr, leave Radarr settings empty.

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Build the program:
   ```bash
   go build -o sonarr-deleter
   ```

5. Run the program:
   ```bash
   ./sonarr-deleter
   ```

## How It Works

1. The program connects to the configured Sonarr/Radarr instance(s)
2. Fetches all managed series/movies and their storage paths
3. Scans the specified storage directory
4. Compares directories and identifies unmanaged ones
5. Lists unmanaged directories
6. Prompts for user confirmation
7. Deletes unmanaged directories upon confirmation

## Safety

- The program always lists directories before deletion
- Requires explicit "yes" confirmation before deleting anything
- Uses `os.RemoveAll()` which permanently deletes directories - use with caution!

## API Keys

To find your API key:
- **Sonarr**: Settings → General → Security → API Key
- **Radarr**: Settings → General → Security → API Key

