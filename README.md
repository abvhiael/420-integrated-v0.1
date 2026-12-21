# Isolated MJ-2 qualification runner

This execution-only ref must never be merged. It checks out the immutable implementation/evidence commit 2aa863c52e395d1e4a78dabef82a589517cb2d2b and runs the outstanding production-pinned build, publication and Chromium acceptance. No existing production or development workflow is removed or disabled. The 8 already-passing unit tests are retained; no unrelated workflows are included. Results apply only to the exact checkout.
