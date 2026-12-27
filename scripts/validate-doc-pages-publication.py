#!/usr/bin/env python3
"""Validate the DOC-17 GitHub Pages publication contract."""
from __future__ import annotations
import sys
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github" / "workflows" / "docs-pages.yml"
HEALTH = ROOT / "scripts" / "validate-doc-publication-health.py"
CONTRACT = ROOT / "docs" / "publication" / "publication-health.json"


def _requires_build_success(expression: str) -> bool:
    """Conservatively prove that every boolean alternative requires build success."""
    import re

    tokens = re.findall(r"'(?:[^']|'')*'|&&|\|\||[()]|[^&|()'\s]+", expression)
    def prove(parts):
        # Remove parentheses only when they enclose the complete expression.
        while parts and parts[0] == '(' and parts[-1] == ')':
            depth = 0
            for i, token in enumerate(parts):
                depth += (token == '(') - (token == ')')
                if depth == 0:
                    break
            if i != len(parts) - 1:
                break
            parts = parts[1:-1]
        for operator in ('||', '&&'):
            depth = 0
            groups = []
            start = 0
            for i, token in enumerate(parts):
                depth += (token == '(') - (token == ')')
                if depth == 0 and token == operator:
                    groups.append(parts[start:i])
                    start = i + 1
            if groups:
                groups.append(parts[start:])
                answers = [prove(group) for group in groups]
                return all(answers) if operator == '||' else any(answers)
        return parts == ['needs.build.result', '==', "'success'"]
    return prove(tokens)


def deploy_requires_successful_build(deploy: dict) -> bool:
    import re

    needs = deploy.get('needs')
    if not (needs == 'build' or (
        isinstance(needs, list) and all(isinstance(item, str) for item in needs)
        and 'build' in needs
    )):
        return False
    condition = deploy.get('if', '')
    if not isinstance(condition, str):
        return False
    # Actions implicitly requires success() unless a status-check function is used.
    if not re.search(r'\b(?:always|cancelled|failure|success)\s*\(', condition):
        return True
    if condition.strip().startswith('\x24{{') and condition.strip().endswith('}}'):
        condition = condition.strip()[3:-2]
    return _requires_build_success(condition.strip())


def main() -> int:
    errors=[]
    try: data=yaml.safe_load(WORKFLOW.read_text(encoding='utf-8'))
    except Exception as exc:
        print(f'420Docs Pages publication FAILED: cannot read workflow: {exc}',file=sys.stderr); return 1
    jobs=data.get('jobs',{}) if isinstance(data,dict) else {}
    build=jobs.get('build',{}) if isinstance(jobs,dict) else {}
    deploy=jobs.get('deploy',{}) if isinstance(jobs,dict) else {}
    steps=build.get('steps',[]) if isinstance(build,dict) else []
    qualify_idx=next((i for i,s in enumerate(steps) if isinstance(s,dict) and s.get('run')=='python scripts/qualify-documentation.py'),None)
    upload_idx=next((i for i,s in enumerate(steps) if isinstance(s,dict) and str(s.get('uses','')).startswith('actions/upload-pages-artifact@')),None)
    manifest_idx=next((i for i,s in enumerate(steps) if isinstance(s,dict) and s.get('name')=='Record publication commit'),None)
    smoke_idx=next((i for i,s in enumerate(steps) if isinstance(s,dict) and s.get('run')=='python scripts/validate-doc-publication-health.py --site-dir site'),None)
    if qualify_idx is None: errors.append('build must run unified scripts/qualify-documentation.py')
    if upload_idx is None: errors.append('build must upload a Pages artifact')
    if qualify_idx is not None and upload_idx is not None and qualify_idx>upload_idx: errors.append('unified qualification must run before artifact upload')
    if manifest_idx is None: errors.append('build must record publication commit identity')
    elif upload_idx is not None and manifest_idx>upload_idx: errors.append('publication identity must be recorded before artifact upload')
    if smoke_idx is None: errors.append('build must smoke-test qualified artifact before upload')
    elif upload_idx is not None and smoke_idx>upload_idx: errors.append('artifact smoke must run before upload')
    deploy_steps=deploy.get('steps',[]) if isinstance(deploy,dict) else []
    if not any(isinstance(s,dict) and s.get('run')=='python scripts/validate-doc-publication-health.py --base-url "$PAGE_URL"' for s in deploy_steps): errors.append('deploy must smoke-test live Pages URL')
    if not deploy_requires_successful_build(deploy): errors.append('deploy must depend on successful build job')
    env=deploy.get('environment',{}) if isinstance(deploy,dict) else {}
    if not isinstance(env,dict) or env.get('name')!='github-pages': errors.append('deploy environment must be github-pages')
    perms=data.get('permissions',{}) if isinstance(data,dict) else {}
    for key,expected in {'contents':'read','pages':'write','id-token':'write'}.items():
        if not isinstance(perms,dict) or perms.get(key)!=expected: errors.append(f'workflow permission {key} must be {expected}')
    concurrency=data.get('concurrency',{}) if isinstance(data,dict) else {}
    if not isinstance(concurrency,dict) or concurrency.get('group')!='pages' or concurrency.get('cancel-in-progress') is not False: errors.append('Pages concurrency must remain rollback-safe')
    if not HEALTH.is_file() or not CONTRACT.is_file(): errors.append('publication health validator/contract missing')
    if errors:
        print(f'420Docs Pages publication FAILED: {len(errors)} defect(s)',file=sys.stderr)
        for e in errors: print(f'- {e}',file=sys.stderr)
        return 1
    print('420Docs Pages publication PASS: qualification, identity, artifact smoke, deployment and live-route smoke are enforced')
    return 0

if __name__=='__main__': raise SystemExit(main())
