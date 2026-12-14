"""Build the public index and check each release before publication."""
import hashlib
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
SLUG = re.compile(r"[a-z][a-z0-9-]{0,63}")
SECRET = re.compile(
    r"-----BEGIN [A-Z ]*PRIVATE KEY-----|(?:gh[pousr]_|github_pat_|sk-)[A-Za-z0-9_-]{16,}"
    r"|AKIA[A-Z0-9]{16}|Bearer\s+\S{12,}|://[^/\s]+:[^/\s]+@"
    r'|"(?:password|api[_-]?key|authorization|client_secret|access_token)"\s*:\s*"[^"]+"',
    re.I,
)


def check(condition, message):
    if not condition:
        raise SystemExit(message)


def entry(path):
    folder = path.parent
    category, slug = folder.relative_to(ROOT).parts
    check(SLUG.fullmatch(category) and SLUG.fullmatch(slug), folder)
    for name in ("README.md", "metadata.json", "sample-input.json", "expected-output.json", "workflow.json", "preview.png"):
        file = folder / name
        check(file.is_file() and not file.is_symlink() and file.stat().st_size, file)
        if file.suffix == ".png":
            check(file.read_bytes().startswith(b"\x89PNG\r\n\x1a\n"), file)
            continue
        text = file.read_text()
        check(not SECRET.search(text), f"Possible credential in {file}")
        if file.suffix == ".json":
            json.loads(text)
    meta = json.loads((folder / "metadata.json").read_text())
    bundle = json.loads(path.read_text())
    root = bundle["root"]
    check(bundle["format"] == "runloom.workflow-release/v1" and bundle["source_team"] == "runloom-examples", path)
    check(isinstance(bundle["requirements"], list) and path.stat().st_size <= 3 * 1024**2, path)
    check(meta["category"] == category and meta["id"] == slug, path)
    check(meta["schema"] == root["schema_version"] == "1.0", path)
    check(all(meta[k] == root[k] for k in ("id", "name", "description", "version")), path)
    check(meta["author"] and isinstance(meta["modelCalls"], int), path)
    sample = folder / "sample-input.json"
    check(sample.stat().st_size <= 256 * 1024 and isinstance(json.loads(sample.read_text()), dict), sample)
    return dict(meta, path=f"{category}/{slug}", sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                inputSha256=hashlib.sha256(sample.read_bytes()).hexdigest())


files = sorted(ROOT.glob("*/*/workflow.json"))
check(files and set(files) == set(ROOT.rglob("workflow.json")), "Use category/slug/workflow.json")
items = [entry(path) for path in files]
check(len({item["id"] for item in items}) == len(items), "Duplicate workflow ID")
catalog = ROOT / "catalog.json"
content = json.dumps(items, ensure_ascii=False, indent=2) + "\n"
if "--check" in sys.argv:
    check(catalog.read_text() == content, "Regenerate catalog.json with python3 scripts/catalog.py")
else:
    catalog.write_text(content)
print(f"Validated {len(items)} releases")
