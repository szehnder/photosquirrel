# Changelog

All notable changes to Photo Squirrel will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Multi-provider AI classification support (OpenAI, Anthropic, Google, Ollama)
- Cluster-based duplicate management system
- Export tracking for flagged images
- Real-time queue monitoring dashboard
- Terminal integration with PTY sessions
- Advanced duplicate detection with confidence scoring
- Plugin architecture for extensibility
- Comprehensive GitHub Actions CI/CD pipeline
- SonarQube Cloud integration
- Issue and PR templates
- Code of Conduct
- Contributing guidelines

### Changed
- Migrated from single Ollama provider to pluggable classification system
- Improved duplicate detection algorithm with multiple confidence factors
- Enhanced UI with ag-grid enterprise tables
- Updated documentation structure with ADRs

### Fixed
- WebSocket connection stability issues
- Queue system reliability improvements
- Test coverage improvements across multiple packages

### Security
- Added security scanning with Trivy and CodeQL
- Implemented proper secret management with environment variables
- Added .env.example for safe configuration sharing

## [0.1.0] - Initial Development

### Added
- Initial project structure with Wails framework
- Basic image scanning and hashing functionality
- PostgreSQL and MongoDB database support
- EXIF metadata extraction
- Basic duplicate detection
- Svelte frontend with Tailwind CSS
- Basic queue system with Redis

[Unreleased]: https://github.com/szehnder/photosquirrel/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/szehnder/photosquirrel/releases/tag/v0.1.0
