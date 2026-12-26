#!/usr/bin/env python3
"""CI-GUARD-02: verify heavy workflows are opt-in without changing their jobs."""
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
WORKFLOWS = (
 "420compliance-c08-5-level3.yml", "420hz-gca-17-level3.yml",
 "explorer-exp-1-9.yml", "explorer-exp-1-10.yml",
 "contracts-foundry.yml", "contracts-genesis.yml", "genesis-address-authority.yml",
 "liftd-l02-13-level3.yml",
 "mig-5-level3.yml", "qualification.yml",
)

def fail(msg):
    raise ValueError("ci-guard-02: " + msg)

# EXP-1.9 is a scoped post-merge regression, not a Level 3 dispatch.
EXP19_PUSH = """  push:
    branches:
      - main
    paths:
      - 'indexer/**'
      - '420-indexer/**'
      - 'explorer/**'
      - 'deployments/indexer/**'
      - 'docker/Dockerfile.420indexer'
      - 'config/420indexer-v1.json'
      - 'testnet/public-services/indexer/**'
      - 'testnet/public-services/explorer/**'
      - 'docs/audit/EXP-1.*'
      - 'scripts/verify-exp-1-*.py'
      - 'scripts/verify-420indexer.py'
      - '.github/workflows/420indexer.yml'
      - '.github/workflows/docs-qualify.yml'
      - '.github/workflows/qualification.yml'
      - '.github/workflows/explorer-exp-1-9.yml'
"""
EXP19_ENV = """          INDEXER_ENGINE_URL: https://engine.invalid.example
          INDEXER_JWT_SECRET: /tmp/420-indexer-exp19-engine.jwt
"""
EXP19_FIXTURE = """          # Validate only the Compose manifest; no external engine connection.
          (umask 077; openssl rand -hex 32 > "$INDEXER_JWT_SECRET")
          trap 'rm -f "$INDEXER_JWT_SECRET"' EXIT
"""

# A single exact evidence-reuse gate for the HSM-R04 administrative delta.
# Normal Explorer main and manual qualifications retain their full original job.
EXP19_HSM_R04_GATE = "  hsm-r04-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main')\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: hsm-r04-scope\n    if: always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-')))\n"
EXP19_ORIGINAL_QUALIFY = "  qualify:\n    if: github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-'))\n"

# Exact SB-17 scheduling wrapper over the retained HSM-R04 gate.
EXP19_SB17_GATE = "  sb17-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope]\n    if: always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main'))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope]\n    if: always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-'))))\n"

# R09 adds one exact archival evidence gate over the existing SB-17/HSM-R04 gates.
# Only this byte-exact scheduling wrapper is recognized; all original jobs and
# conditions are still compared after normalization.
EXP19_HSM_R09_GATE = "  hsm-r09-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope]\n    if: always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope]\n    if: always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main')))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope]\n    if: always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-')))))\n"

# Exact HSM-R10 wrapper over the retained R09/SB-17/HSM-R04 jobs.
EXP19_HSM_R10_GATE = "  hsm-r10-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r10-closeout-scope.yml\n  hsm-r09-scope:\n    needs: [hsm-r10-scope]\n    if: always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope, hsm-r10-scope]\n    if: always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout')))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope, hsm-r10-scope]\n    if: always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main'))))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope, hsm-r10-scope]\n    if: always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-'))))))\n"

# Exact HSM-R11 wrapper over the retained R10 jobs.
EXP19_HSM_R11_GATE = "  hsm-r11-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r11-shared-services') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R11:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r11-closeout-scope.yml\n  hsm-r10-scope:\n    needs: [hsm-r11-scope]\n    if: always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r10-closeout-scope.yml\n  hsm-r09-scope:\n    needs: [hsm-r10-scope, hsm-r11-scope]\n    if: always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:')))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope, hsm-r10-scope, hsm-r11-scope]\n    if: always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout'))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope]\n    if: always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main')))))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope]\n    if: always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-')))))))\n"

EXP19_HSM_R12_GATE = "  hsm-r12-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r12-persistence-recovery') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R12:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r12-closeout-scope.yml\n  hsm-r11-scope:\n    needs: [hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r11-shared-services') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R11:'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r11-closeout-scope.yml\n  hsm-r10-scope:\n    needs: [hsm-r11-scope, hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:')))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r10-closeout-scope.yml\n  hsm-r09-scope:\n    needs: [hsm-r10-scope, hsm-r11-scope, hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:'))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout')))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main'))))))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope]\n    if: always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-'))))))))\n"

EXP19_HSM_R13_GATE = "  hsm-r13-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r13-security-supply-chain') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R13:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r13-closeout-scope.yml\n  hsm-r12-scope:\n    needs: [hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r12-persistence-recovery') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R12:'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r12-closeout-scope.yml\n  hsm-r11-scope:\n    needs: [hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r11-shared-services') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R11:')))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r11-closeout-scope.yml\n  hsm-r10-scope:\n    needs: [hsm-r11-scope, hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:'))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r10-closeout-scope.yml\n  hsm-r09-scope:\n    needs: [hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:')))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout'))))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main')))))))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope]\n    if: always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-')))))))))\n"

EXP19_HSM_R14_GATE = "  hsm-r14-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r14-deployment-packaging') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R14:'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r14-closeout-scope.yml\n  hsm-r13-scope:\n    needs: [hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r13-security-supply-chain') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R13:'))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r13-closeout-scope.yml\n  hsm-r12-scope:\n    needs: [hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r12-persistence-recovery') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R12:')))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r12-closeout-scope.yml\n  hsm-r11-scope:\n    needs: [hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r11-shared-services') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R11:'))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r11-closeout-scope.yml\n  hsm-r10-scope:\n    needs: [hsm-r11-scope, hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r10-indexer-analytics') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R10:')))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r10-closeout-scope.yml\n  hsm-r09-scope:\n    needs: [hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r09-merchant-operations') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'HSM-R09:'))))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r09-closeout-scope.yml\n  sb17-scope:\n    needs: [hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (((github.event_name == 'pull_request' && github.head_ref == 'feature/shutterbud-sb17') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && startsWith(github.event.head_commit.message, 'SB-17 closeout')))))))))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/sb17-closeout-scope.yml\n  hsm-r04-scope:\n    needs: [sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && !failure() && !cancelled() && ((github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r04-payment') || (github.event_name == 'push' && github.ref == 'refs/heads/main'))))))))\n    permissions:\n      contents: read\n      actions: read\n    uses: ./.github/workflows/hsm-r04-closeout-scope.yml\n  qualify:\n    needs: [hsm-r04-scope, sb17-scope, hsm-r09-scope, hsm-r10-scope, hsm-r11-scope, hsm-r12-scope, hsm-r13-scope, hsm-r14-scope]\n    if: always() && !cancelled() && (needs.hsm-r14-scope.result == 'skipped' || (needs.hsm-r14-scope.result == 'success' && needs.hsm-r14-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r13-scope.result == 'skipped' || (needs.hsm-r13-scope.result == 'success' && needs.hsm-r13-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r12-scope.result == 'skipped' || (needs.hsm-r12-scope.result == 'success' && needs.hsm-r12-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r11-scope.result == 'skipped' || (needs.hsm-r11-scope.result == 'success' && needs.hsm-r11-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r10-scope.result == 'skipped' || (needs.hsm-r10-scope.result == 'success' && needs.hsm-r10-scope.outputs.isolated != 'true')) && (always() && !cancelled() && (needs.hsm-r09-scope.result == 'skipped' || (needs.hsm-r09-scope.result == 'success' && needs.hsm-r09-scope.outputs.isolated != 'true')) && (always() && (needs.sb17-scope.result == 'skipped' || (needs.sb17-scope.result == 'success' && needs.sb17-scope.outputs.isolated != 'true')) && (always() && !failure() && !cancelled() && needs.hsm-r04-scope.outputs.isolated != 'true' && (github.event_name != 'pull_request' || !(startsWith(github.head_ref, 'audit/') || contains(github.head_ref, '-audit-'))))))))))\n"

def normalize_exp19_r14(jobs):
    if EXP19_HSM_R14_GATE in jobs:
        if jobs.count(EXP19_HSM_R14_GATE) != 1:
            fail("duplicate HSM-R14 Explorer gate")
        return jobs.replace(EXP19_HSM_R14_GATE, EXP19_HSM_R13_GATE, 1), True
    if "hsm-r14-scope" in jobs:
        fail("Explorer HSM-R14 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_r13(jobs):
    if EXP19_HSM_R13_GATE in jobs:
        if jobs.count(EXP19_HSM_R13_GATE) != 1:
            fail("duplicate HSM-R13 Explorer gate")
        return jobs.replace(EXP19_HSM_R13_GATE, EXP19_HSM_R12_GATE, 1), True
    if "hsm-r13-scope" in jobs:
        fail("Explorer HSM-R13 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_r12(jobs):
    if EXP19_HSM_R12_GATE in jobs:
        if jobs.count(EXP19_HSM_R12_GATE) != 1:
            fail("duplicate HSM-R12 Explorer gate")
        return jobs.replace(EXP19_HSM_R12_GATE, EXP19_HSM_R11_GATE, 1), True
    if "hsm-r12-scope" in jobs:
        fail("Explorer HSM-R12 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_r11(jobs):
    if EXP19_HSM_R11_GATE in jobs:
        if jobs.count(EXP19_HSM_R11_GATE) != 1:
            fail("duplicate HSM-R11 Explorer gate")
        return jobs.replace(EXP19_HSM_R11_GATE, EXP19_HSM_R10_GATE, 1), True
    if "hsm-r11-scope" in jobs:
        fail("Explorer HSM-R11 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_r10(jobs):
    if EXP19_HSM_R10_GATE in jobs:
        if jobs.count(EXP19_HSM_R10_GATE) != 1:
            fail("duplicate HSM-R10 Explorer gate")
        return jobs.replace(EXP19_HSM_R10_GATE, EXP19_HSM_R09_GATE, 1), True
    if "hsm-r10-scope" in jobs:
        fail("Explorer HSM-R10 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_r09(jobs):
    if EXP19_HSM_R09_GATE in jobs:
        if jobs.count(EXP19_HSM_R09_GATE) != 1:
            fail("duplicate HSM-R09 Explorer gate")
        return jobs.replace(EXP19_HSM_R09_GATE, EXP19_SB17_GATE, 1), True
    if "hsm-r09-scope" in jobs:
        fail("Explorer HSM-R09 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_sb17(jobs):
    if EXP19_SB17_GATE in jobs:
        if jobs.count(EXP19_SB17_GATE) != 1:
            fail("duplicate SB-17 Explorer gate")
        return jobs.replace(EXP19_SB17_GATE, EXP19_HSM_R04_GATE, 1), True
    if "sb17-scope" in jobs:
        fail("Explorer SB-17 gate differs from exact evidence scope")
    return jobs, False

def normalize_exp19_jobs(jobs):
    if EXP19_HSM_R04_GATE in jobs:
        if jobs.count(EXP19_HSM_R04_GATE) != 1:
            fail("duplicate HSM-R04 Explorer gate")
        return jobs.replace(EXP19_HSM_R04_GATE, EXP19_ORIGINAL_QUALIFY, 1), True
    if "hsm-r04-scope" in jobs:
        fail("Explorer HSM-R04 gate differs from exact evidence scope")
    return jobs, False

def check(before, after, name):
    def split(source):
        marker = "\njobs:"
        idx = source.find(marker)
        if idx < 0:
            fail(name + ": missing jobs")
        return source[:idx], source[idx:]
    old_top, old_jobs = split(before)
    new_top, new_jobs = split(after)
    if name == 'explorer-exp-1-9.yml':
        if EXP19_PUSH not in new_top:
            fail(name + ': missing exact scoped main trigger')
        new_top = new_top.replace(EXP19_PUSH, '', 1)
        old_jobs, old_r14 = normalize_exp19_r14(old_jobs)
        new_jobs, new_r14 = normalize_exp19_r14(new_jobs)
        if old_r14 and not new_r14:
            fail(name + ': exact HSM-R14 gate removed')
        old_jobs, old_r13 = normalize_exp19_r13(old_jobs)
        new_jobs, new_r13 = normalize_exp19_r13(new_jobs)
        if old_r13 and not new_r13:
            fail(name + ': exact HSM-R13 gate removed')
        old_jobs, old_r12 = normalize_exp19_r12(old_jobs)
        new_jobs, new_r12 = normalize_exp19_r12(new_jobs)
        if old_r12 and not new_r12:
            fail(name + ': exact HSM-R12 gate removed')
        old_jobs, old_r11 = normalize_exp19_r11(old_jobs)
        new_jobs, new_r11 = normalize_exp19_r11(new_jobs)
        if old_r11 and not new_r11:
            fail(name + ': exact HSM-R11 gate removed')
        old_jobs, old_r10 = normalize_exp19_r10(old_jobs)
        new_jobs, new_r10 = normalize_exp19_r10(new_jobs)
        if old_r10 and not new_r10:
            fail(name + ': exact HSM-R10 gate removed')
        old_jobs, old_r09 = normalize_exp19_r09(old_jobs)
        new_jobs, new_r09 = normalize_exp19_r09(new_jobs)
        if old_r09 and not new_r09:
            fail(name + ': exact HSM-R09 gate removed')
        old_jobs, old_sb17 = normalize_exp19_sb17(old_jobs)
        new_jobs, new_sb17 = normalize_exp19_sb17(new_jobs)
        if old_sb17 and not new_sb17:
            fail(name + ': exact SB-17 gate removed')
        old_jobs, old_gate = normalize_exp19_jobs(old_jobs)
        new_jobs, new_gate = normalize_exp19_jobs(new_jobs)
        if old_gate and not new_gate:
            fail(name + ': exact HSM-R04 gate removed')
        if EXP19_ENV not in old_jobs:
            old_jobs = old_jobs.replace('          INDEXER_RPC_URL: https://rpc.invalid.example\n', '          INDEXER_RPC_URL: https://rpc.invalid.example\n' + EXP19_ENV, 1)
            old_jobs = old_jobs.replace('          mkdir -p /tmp/420consensus\n', EXP19_FIXTURE + '          mkdir -p /tmp/420consensus\n', 1)
    if old_jobs != new_jobs:
        fail(name + ": test inventory or job definitions changed")
    if "\n  workflow_dispatch:" not in new_top:
        fail(name + ": missing explicit dispatch")
    for event in ("push:", "pull_request:", "pull_request_target:", "schedule:"):
        if "\n  " + event in new_top:
            fail(name + ": implicit heavy trigger " + event)
    if not old_top:
        fail(name + ": missing baseline")
    if new_top.split("\non:\n",1)[0] != old_top.split("\non:\n",1)[0]:
        fail(name + ": workflow name or header changed")
    return True

# Preserve the retired owner separately from the active integrated inventory.
# The original baseline and retirement commit are immutable Git evidence.
RETIRED_HIGHCOUNTRY = {
    "path": ".github/workflows/highcountry-r06-level3.yml",
    "historical_base": "70e8d6968033d8889bd77ef09c634627afda7c0f",
    "historical_blob": "da1e2f5c2f4177b43bf062b60f309b5803caa962",
    "retirement": "9d132667d5cc7b40a5ed549cc1d0375202785077",
    "destination": "abvhiael/HighCountry",
    "destination_observed_head": "3c4e521eca344058216a21a196e8afb018ce5fe9",
}


def verify_retired(git):
    r = RETIRED_HIGHCOUNTRY
    path = r["path"]
    historical = git("rev-parse", r["historical_base"] + ":" + path)
    if historical != r["historical_blob"]:
        fail("retired HighCountry historical identity drift")
    if git("merge-base", r["retirement"], "HEAD") != r["retirement"]:
        fail("HighCountry retirement is not in candidate ancestry")
    for ref in (r["retirement"], "HEAD"):
        if git("ls-tree", "-r", ref, "--", path):
            fail("retired HighCountry workflow reintroduced: " + ref)
    if (ROOT / path).exists():
        fail("retired HighCountry workflow present in working tree")
    print("PASS historical HighCountry inventory; retirement ancestry and absence verified")


def main():
    if len(sys.argv) != 2:
        fail("usage: verify-trigger-isolation.py BASE_SHA")
    base = sys.argv[1]
    def git(*args):
        return subprocess.run(['git', *args], cwd=ROOT, text=True, capture_output=True, check=True).stdout.strip()
    verify_retired(git)
    for name in WORKFLOWS:
        path = ".github/workflows/" + name
        before = subprocess.run(["git", "show", base + ":" + path],
                                cwd=ROOT, text=True, capture_output=True, check=True).stdout
        after = (ROOT / path).read_text()
        check(before, after, name)
        print("PASS", name, "scoped main regression; retained jobs" if name == "explorer-exp-1-9.yml" else "manual-only; identical job inventory")
    print("PASS: nine manual-only workflows, one scoped EXP-1.9 main regression, one retired historical inventory")

if __name__ == "__main__":
    try:
        main()
    except (ValueError, subprocess.CalledProcessError) as err:
        print(err, file=sys.stderr)
        sys.exit(1)
