# Photo Squirrel

A desktop application for finding and managing duplicate images using perceptual hashing and EXIF data analysis. Built with Go (backend) and Svelte (frontend) using the Wails framework.

## What is Photo Squirrel?

Photo Squirrel is an intelligent image deduplication tool that helps you find and manage duplicate images in your photo library. It uses advanced image hashing algorithms to detect similar images even when they have been resized, compressed, or slightly modified.

### Key Features

- **Perceptual Image Hashing**: Detects similar images using average hash algorithms
- **EXIF Data Extraction**: Analyzes camera metadata, GPS coordinates, and other image properties
- **Batch Processing**: Efficiently processes large photo libraries with configurable worker pools
- **Interactive UI**: Modern desktop interface for browsing and comparing potential duplicates
- **Database Storage**: Persistent storage of image metadata and scan results
- **Configurable Thresholds**: Adjustable similarity and file size thresholds

## How It Works

### 1. Image Discovery
The application scans specified directories for image files (JPEG, PNG, TIFF, etc.) and creates a database record for each image found.

### 2. Image Analysis
For each image, Photo Squirrel:
- Generates a perceptual hash using the average hash algorithm
- Extracts EXIF metadata (camera settings, GPS data, timestamps)
- Calculates file size and other properties
- Stores all data in a PostgreSQL database

### 3. Duplicate Detection
The system compares image hashes using Hamming distance to find similar images:
- Images with hash distance below the configured threshold are flagged as potential duplicates
- Confidence scores are calculated based on hash similarity
- Results are stored for review in the UI

### 4. Interactive Review
The desktop interface allows you to:
- Browse all scanned images with pagination and sorting
- View potential duplicate pairs with confidence scores
- Compare images side-by-side with thumbnails
- Archive or ignore duplicate matches

## Architecture

```mermaid
graph TD
    A[User Interface - Svelte/Wails] --> B[Go Backend]
    B --> C[Image Scanner]
    B --> D[Hash Generator]
    B --> E[EXIF Extractor]
    B --> F[Duplicate Detector]
    
    C --> G[File System]
    D --> H[Image Processing]
    E --> I[EXIF Parser]
    F --> J[Hash Comparison]
    
    B --> K[PostgreSQL Database]
    K --> L[Image Metadata]
    K --> M[Scan Passes]
    K --> N[Potential Matches]
    
    subgraph "Image Processing Pipeline"
        O[Worker Pool] --> P[Concurrent Processing]
        P --> Q[Hash Generation]
        P --> R[EXIF Extraction]
        P --> S[Database Storage]
    end
    
    subgraph "Duplicate Detection"
        T[Hash Comparison Engine] --> U[Distance Calculation]
        U --> V[Threshold Filtering]
        V --> W[Match Generation]
    end
    
    subgraph "User Interface"
        X[Scan Management] --> Y[Image Browser]
        Y --> Z[Match Viewer]
        Z --> AA[Comparison Modal]
    end
```

## Technology Stack

### Backend
- **Go**: Core application logic and image processing
- **Wails**: Desktop application framework
- **PostgreSQL**: Database for image metadata and scan results
- **GORM**: Object-relational mapping
- **goimagehash**: Perceptual hashing library
- **goexif**: EXIF data extraction

### Frontend
- **Svelte**: Modern reactive UI framework
- **TypeScript**: Type-safe JavaScript
- **Tailwind CSS**: Utility-first styling
- **TanStack Table**: Data table component
- **Vite**: Build tool and development server

## Installation & Setup

### Prerequisites
- Go 1.16 or later
- Node.js 16 or later
- PostgreSQL database
- Git

### Quick Start

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd imagehoarder
   ```

2. **Install dependencies**:
   ```bash
   # Install Go dependencies
   go mod download
   
   # Install frontend dependencies
   cd frontend
   npm install
   cd ..
   ```

3. **Set up the database**:
   ```bash
   # Run database migrations
   task db-up
   ```

4. **Build and run**:
   ```bash
   # Generate TypeScript definitions
   task gen-ts
   
   # Build the application
   wails build
   
   # Run in development mode
   wails dev
   ```

## Configuration

The application can be configured through environment variables or configuration files:

```bash
# Database Configuration
SZ_PSQL_HOST=localhost
SZ_PSQL_PORT=5432
SZ_PSQL_USER=your_db_user
SZ_PSQL_PASSWORD=your_db_password
SZ_PSQL_DATABASE=your_db_name

# Processing Configuration
SZ_CONCURRENT_WORKERS=4
SZ_DISTANCE_THRESHOLD=10
SZ_SIZE_THRESHOLD=1024
```

## Usage

### Desktop Application
1. Launch the Photo Squirrel desktop application
2. Click "New Scan" to select a folder to scan
3. Wait for the scan to complete
4. Browse the results in the main interface
5. Click on potential matches to compare images side-by-side

### Command Line Interface
The application also provides CLI commands for batch processing:

```bash
# Scan a directory for images
task find-downloads /path/to/photos

# Generate TypeScript definitions
task gen-ts

# Database management
task db-up      # Run migrations
task db-down    # Rollback migrations
task db-reset   # Reset database
```

## Development

### Project Structure
```
imagehoarder/
├── cmd/                    # Command-line applications
├── frontend/              # Svelte frontend application
├── pkg/                   # Go packages
│   ├── app/              # Main application logic
│   ├── compare/          # Image comparison engine
│   ├── finder/           # Image discovery and processing
│   ├── models/           # Data models and types
│   └── ...
├── migrations/           # Database migrations
└── testdata/            # Test images and data
```

### Development Commands
```bash
# Start development server
wails dev

# Build for production
wails build

# Run tests
go test ./...

# Generate TypeScript types
task gen-ts
```

## Database Schema

The application uses PostgreSQL with the following main tables:
- `image_files`: Stores image metadata and hashes
- `scan_passes`: Tracks scanning sessions
- `potential_matches`: Stores detected duplicate pairs
- `potential_match_details`: Detailed match information with thumbnails

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

[Add your license information here]

## Acknowledgments

- Built with [Wails](https://wails.io/) for cross-platform desktop development
- Uses [goimagehash](https://github.com/corona10/goimagehash) for perceptual hashing
- Powered by [Svelte](https://svelte.dev/) for the user interface