# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in goqb, please report it responsibly.

**Do not open a public GitHub issue for security vulnerabilities.**

Instead, please email: **wahyu@wprimadi.com**

Include the following in your report:

- Description of the vulnerability
- Steps to reproduce the issue
- Potential impact
- Suggested fix (if any)

## Response Timeline

- **Acknowledgment**: Within 48 hours
- **Initial assessment**: Within 5 business days
- **Fix and release**: Dependent on severity, typically within 14 days for critical issues

## Supported Versions

| Version | Supported |
|---------|-----------|
| Latest  | Yes       |

## Security Design

goqb is designed with security as a default:

- All queries use parameterized binding to prevent SQL injection
- Table and column identifiers are validated against a strict regex pattern
- `UnsafeRaw()` requires explicit opt-in and logs a warning when used
- No user input is ever interpolated into SQL strings
