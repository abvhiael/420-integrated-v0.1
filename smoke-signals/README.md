# SmokeSignals
Standalone 420Integrated post-Genesis application. The repository preview is a design-system demonstration, not a launched social network. Registry ID is deliberately unset.
Build from repository root: `python smoke-signals/qualification/qualify_artwork.py --build /tmp/ss01-dist` (Python and Pillow 11.3.0). Run `python smoke-signals/qualification/test_artwork.py` and `node --test smoke-signals/web/tests/*.test.mjs`. Only the generated dist is publishable, never the raw source directory.
See [roadmap](../docs/smoke-signals/SMOKESIGNALS-ROADMAP.md) and [acceptance](../docs/smoke-signals/SMOKESIGNALS-ACCEPTANCE-REGISTER.md).

Security-qualified backend build: `bash smoke-signals/qualification/build_backend.sh /absolute/path/smoke-signals`. The application rejects startup with a Go runtime older than 1.26.12 or a prerelease; this scoped requirement does not change the root Go module or other applications. Operators must use the qualified build for migrations and service startup.
