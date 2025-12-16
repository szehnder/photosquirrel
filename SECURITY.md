# Security Policy

## Supported Versions

We release patches for security vulnerabilities for the following versions:

| Version | Supported          |
| ------- | ------------------ |
| main    | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

If you discover a security vulnerability in Photo Squirrel, please follow these steps:

### 1. Contact Us Privately

Report security issues by creating a private security advisory:

1. Go to the [Security Advisories](https://github.com/szehnder/photosquirrel/security/advisories) page
2. Click "Report a vulnerability"
3. Fill out the form with details about the vulnerability

Alternatively, you can:
- Open a [Discussion](https://github.com/szehnder/photosquirrel/discussions) with a generic title (don't disclose the vulnerability publicly)
- Tag it as "Security" if possible
- Include contact information so we can discuss privately

### 2. What to Include

When reporting a vulnerability, please include:

- **Description**: A clear description of the vulnerability
- **Impact**: What an attacker could do with this vulnerability
- **Steps to Reproduce**: Detailed steps to reproduce the issue
- **Affected Components**: Which parts of the codebase are affected
- **Suggested Fix**: If you have ideas on how to fix it (optional)
- **CVE ID**: If already assigned (optional)

### 3. Response Timeline

- **Initial Response**: Within 48 hours
- **Status Update**: Within 7 days
- **Fix Timeline**: Depends on severity
  - Critical: Within 7 days
  - High: Within 30 days
  - Medium: Within 90 days
  - Low: Next release cycle

### 4. Disclosure Policy

- We ask that you give us reasonable time to fix the vulnerability before public disclosure
- We will credit you in the security advisory and release notes (unless you prefer to remain anonymous)
- We will coordinate with you on the disclosure timeline
- Once fixed, we will publish a security advisory

## Security Best Practices

When using Photo Squirrel, please follow these security best practices:

### API Keys and Secrets

- **Never commit API keys** to version control
- Use the `.env` file for sensitive configuration (already in `.gitignore`)
- Rotate API keys regularly if they may have been exposed
- Use read-only API keys when possible for classification providers

### Database Security

- **Use strong passwords** for PostgreSQL/MongoDB
- **Enable SSL/TLS** for database connections in production
- **Restrict database access** to localhost or trusted networks
- **Regular backups** to prevent data loss

### File System Access

- **Run with minimal permissions** - don't run as root/administrator
- **Scan only trusted directories** - the app has full read access to scanned paths
- **Be cautious with export paths** - ensure proper permissions on export directories

### Network Security

- **Redis security**: Use password authentication for Redis
- **Firewall rules**: Restrict Redis and database ports to localhost
- **API endpoints**: If exposing queue monitoring, use authentication

### Dependencies

- **Keep dependencies updated**: Regularly run `go get -u ./...` and `npm update`
- **Review dependencies**: Use tools like `go mod why` to understand dependencies
- **Scan for vulnerabilities**: Use `npm audit` and security scanners

### Data Privacy

- **Image data**: All image processing happens locally by default
- **Classification data**: When using cloud providers (OpenAI, Anthropic, Google), images are sent to their APIs
- **Metadata**: EXIF data may contain location and personal information
- **Local-only option**: Use Ollama provider for fully local classification

## Known Security Considerations

### Current Limitations

1. **Image Upload to Classification Providers**: When using cloud-based classification (OpenAI, Anthropic, Google), images are uploaded to third-party services. Use Ollama for local-only processing if this is a concern.

2. **EXIF Data Handling**: The application reads and stores EXIF metadata, which may contain sensitive location data. Be aware when sharing or exporting images.

3. **File System Access**: The application requires read access to scanned directories and write access to the database and export paths.

### Mitigations

- All sensitive configuration is stored in `.env` files (gitignored)
- Database credentials are never logged or exposed in the UI
- API keys are stored in environment variables, not in code
- The application uses parameterized queries to prevent SQL injection
- User input is validated before processing

## Security Features

### Current Security Measures

- [x] Environment-based configuration (no hardcoded secrets)
- [x] SQL injection prevention (parameterized queries via GORM)
- [x] Input validation on file paths and user inputs
- [x] Secure dependency management (go.sum verification)
- [x] GitHub Actions security scanning (Trivy, CodeQL when available)
- [x] SonarQube Cloud integration for code quality and security analysis

### Planned Security Enhancements

- [ ] Optional image anonymization before classification
- [ ] Audit logging for file operations
- [ ] Rate limiting for API calls
- [ ] Encrypted database option
- [ ] Two-factor authentication for sensitive operations

## Acknowledgments

We appreciate the security research community's efforts in keeping open-source software secure. If you report a vulnerability, we will acknowledge your contribution in our security advisories (with your permission).

---

For general questions about Photo Squirrel, please use [GitHub Discussions](https://github.com/szehnder/photosquirrel/discussions).

For security-related questions, please follow the reporting process outlined above.
