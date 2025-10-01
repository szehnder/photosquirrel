# GitHub Actions Workflows

This directory contains CI/CD workflows for the Photo Squirrel application.

## Workflows

### `build.yaml` - Simple Wails Build
Fast local build workflow for testing the Wails application build process.

**Run locally:**
```bash
act -W .github/workflows/build.yaml
```

Or by job name:
```bash
act -j wails-build
```

### `ci-cd.yml` - Full CI/CD Pipeline
Complete CI/CD pipeline with:
- Test & Coverage
- Multi-platform builds (Linux, Windows, macOS for amd64/arm64)
- Docker image building
- Automated releases

**Run locally:**
```bash
# Run all jobs
act -W .github/workflows/ci-cd.yml

# Run specific job
act -W .github/workflows/ci-cd.yml -j test
act -W .github/workflows/ci-cd.yml -j build
act -W .github/workflows/ci-cd.yml -j docker
```

## Common Issues

### Multiple workflows running
If you see output from both workflows when running `act -j build`, it's because both workflows have jobs named "build". Use the `-W` flag to specify which workflow file to run:

```bash
# ✅ Correct - runs only the simple build
act -W .github/workflows/build.yaml

# ❌ Confusing - runs both workflows' "build" jobs
act -j build
```

### Webkit libraries not found
The build requires GTK3 and webkit2gtk libraries. These are installed automatically in the workflow, but caching system dependencies can cause issues in `act` (local testing).

**If you see linker errors like:**
```
/usr/bin/ld: cannot find -lwebkit2gtk-4.1
/usr/bin/ld: cannot find -lgtk-3
```

**Solution:** The apt cache step has been removed from the workflow to ensure dependencies are always fresh. Each run will install them, but this is necessary for reliable builds in Docker containers.

### Job Dependencies
The CI/CD pipeline has job dependencies:
- `build` depends on `test`
- `docker` depends on `test`
- `release` depends on `build` and `docker`

Use `--job` flag to run a specific job with its dependencies, or use `-j` to run just that job.

## Testing Locally with act

Install act: https://github.com/nektos/act

```bash
# Install on Linux/macOS
curl https://raw.githubusercontent.com/nektos/act/master/install.sh | sudo bash

# Or use package manager
brew install act  # macOS
yay -S act        # Arch Linux
```

Then run workflows as shown above.
