# Build Issue: Missing olm Crypto Dependencies

## Problem
The bridge currently requires build tags `nocrypto,noimages` to compile successfully due to missing system-level olm (Olm cryptographic library) dependencies.

## Current Error
```
fatal error: olm/olm.h: No such file or directory
```

## Current Workaround
Build with exclusion tags:
```bash
go build -tags "nocrypto,noimages" -o matrix-hospitable-bridge ./main.go
```

## Root Cause
- mautrix v0.25.0 includes crypto dependencies that require olm development headers
- System is missing `libolm-dev` package or equivalent
- Cannot install via sudo due to permission issue on this machine

## Required System Dependencies
To enable full crypto support, install:

### Ubuntu/Debian:
```bash
sudo apt install libolm-dev
```

### Alpine:
```bash
sudo apk add olm-dev
```

### macOS:
```bash
brew install libolm
```

## Impact
**Current limitations with `nocrypto,noimages` build:**
- ❌ No end-to-end encryption support
- ❌ No image processing capabilities
- ❌ Missing some Matrix crypto features

**Future goals:**
- ✅ Support end-to-end encryption for Hospitable bridge
- ✅ Enable image processing for attachments
- ✅ Full Matrix feature compatibility

## Resolution Steps
1. Fix sudo permissions on build machine
2. Install `libolm-dev` system package
3. Remove build tags from build process
4. Test full crypto functionality
5. Update build documentation

## Priority
**Medium** - Bridge works without crypto for now, but E2E encryption is important for production deployments handling sensitive guest communications.

## Related Files
- `go.mod` - Contains mautrix v0.25.0 dependency
- `main.go` - Entry point that pulls in crypto dependencies
- Build scripts and documentation

---
*Created: August 2025*
*Status: Workaround in place, awaiting system dependency resolution*