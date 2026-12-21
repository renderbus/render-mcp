"""Build an offline, allowlisted candidate. Never publishes or modifies an existing version."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import tomllib
import zipfile

ROOT = Path(__file__).resolve().parents[1]
MANIFEST = "scripts/source.txt"
PLATFORMS = ("windows-amd64", "linux-amd64", "darwin-arm64")
ENV = dict(os.environ, GOWORK="off", GOPROXY="off", GOTOOLCHAIN="local",
           CGO_ENABLED="0", GOFLAGS="-buildvcs=false", GOENV="off")
for key in ("GOOS", "GOARCH", "GOROOT", "RFT_CLI_PATH"):
    ENV.pop(key, None)
SECRET = re.compile(
    r"(?i)(?:[a-z]:[\\/]users[\\/]|/(?:home|users)/|-----BEGIN [A-Z ]*PRIVATE KEY"
    r"|AKIA[A-Z0-9]{16}|gh[pousr]_[A-Za-z0-9]{30,}|(?:\d{1,3}\.){3}\d{1,3}\b"
    r"|(?:password|secret|token|api_key)\s*[:=]\s*['\"][^'\"]{6}"
    r"|https?://(?!(?:www\.apache\.org|apache\.org|modelcontextprotocol\.io)/))")


def require(ok, reason):
    if not ok:
        raise SystemExit(reason)


def run(root, *args, **extra):
    return subprocess.check_output(args, cwd=root, env={**ENV, **extra},
                                   text=True, timeout=600).strip()


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(root):
    files = (root / MANIFEST).read_text("utf8").splitlines()
    require(files == sorted(set(files)) and MANIFEST in files, "Invalid manifest")
    for name in files:
        path = root / name
        require(re.fullmatch(r"[A-Za-z0-9_./-]+", name) and
                all(p not in ("", ".", "..", ".git", "dist") for p in name.split("/"))
                and path.resolve() == path and path.is_file(), f"Invalid path {name}")
        raw = path.read_bytes()
        require(len(raw) < 512000 and b"\0" not in raw, f"Unexpected file {name}")
        text = raw.decode("utf8")
        for i, line in enumerate(text.splitlines(), 1):
            require(not SECRET.search(line), f"Review {name} line {i}")
        if name.endswith(".json"):
            json.loads(text)
        if name.endswith(".toml"):
            tomllib.loads(text)
        if name.endswith(".md"):
            for link in re.findall(r"\]\(([^)#]+)\)", text):
                if not link.startswith("https:" + "//"):
                    require((path.parent / link).resolve().is_relative_to(root)
                            and (path.parent / link).exists(), f"Broken link in {name}")
    if (root / ".git").exists():
        tracked = run(root, "git", "ls-files").splitlines()
        require(sorted(tracked) == files, "Review tracked files against source.txt")
    required = {"LICENSE", "NOTICE", "licenses/go/LICENSE", "THIRD_PARTY_NOTICES.md",
                "go.mod", "scripts/release.py", "SECURITY.md"}
    require(required.issubset(files), "Missing mandatory files")
    version = re.search(r'^const Version = "(\d+\.\d+\.\d+(?:-rc\.\d+)?)"$',
                        (root / "internal/server/server.go").read_text(), re.M)[1]
    go = run(root, "go", "env", "GOVERSION")
    require((root / "go.mod").read_text().split() == ["module", "renderbus-mcp", "go", go[2:]],
            "Use exact Go version from go.mod, review any dependency changes")
    goroot = Path(run(root, "go", "env", "GOROOT"))
    require((goroot / "LICENSE").read_text() == (root / "licenses/go/LICENSE").read_text(),
            "Go license mismatch")
    require(not run(root, "gofmt", "-l", "cmd", "internal", "testdata"), "Run gofmt")
    print(f"Checked {len(files)} files, {version}, {go}", flush=True)
    return files, version, go


def archive(path, prefix, root, files, binary=None):
    with zipfile.ZipFile(path, "w") as z:
        for name in files + ([binary.name] if binary else []):
            exe = binary and name == binary.name
            entry = zipfile.ZipInfo(prefix + "/" + name)
            entry.create_system = 3
            entry.external_attr = (0o100755 if exe else 0o100644) << 16
            data = (binary if exe else root / name).read_bytes()
            z.writestr(entry, data.replace(b"\r\n", b"\n") if not exe else data,
                       zipfile.ZIP_DEFLATED, compresslevel=9)
    with zipfile.ZipFile(path) as z:
        require(z.testzip() is None, "Archive integrity failure")


def component(ref, name, version, kind, license_id):
    return {"bom-ref": ref, "type": kind, "name": name, "version": version,
            "licenses": [{"license": {"id": license_id}}]}


def build(stage, out, files, version, go):
    prefix = "renderbus-mcp-" + version
    source = out / (prefix + "-source.zip")
    archive(source, prefix, ROOT, files)
    with zipfile.ZipFile(source) as z:
        z.extractall(stage)
    root = stage / prefix
    require(inspect(root) == (files, version, go), "Source mismatch")
    for argv in (["go", "build", "-trimpath", "./..."], ["go", "vet", "./..."],
                 ["go", "test", "-count=1", "./..."], [sys.executable, "scripts/smoke.py"],
                 [sys.executable, "-B", "scripts/test_release.py"]):
        print(" ".join(argv[1:]), run(root, *argv), "PASS", flush=True)
    docs = [n for n in files if n.startswith(("docs/", "licenses/", "examples/"))
            or n in ("LICENSE", "NOTICE", "README.md", "README.en.md", "SECURITY.md",
                     "THIRD_PARTY_NOTICES.md", "CHANGELOG.md")]
    for target in PLATFORMS:
        system, arch = target.split("-")
        opts = dict(GOOS=system, GOARCH=arch)
        deps = run(root, "go", "list", "-deps", "-test", "-f",
                   "{{if not .Standard}}{{.ImportPath}}{{end}}", "./...", **opts)
        require(all(n.startswith("renderbus-mcp/") for n in deps.splitlines()),
                "Nonstandard dependency found")
        binary = stage / ("renderbus-mcp.exe" if system == "windows" else "renderbus-mcp")
        run(root, "go", "build", "-trimpath", "-o", binary, "./cmd/renderbus-mcp", **opts)
        metadata = run(root, "go", "version", "-m", binary)
        require(go in metadata and "GOOS="+system in metadata and "GOARCH="+arch in metadata
                and "vcs.revision" not in metadata and "\tdep\t" not in metadata, target)
        if run(root, "go", "env", "GOHOSTOS") == system and run(root, "go", "env", "GOHOSTARCH") == arch:
            require(run(root, binary, "--version") == version, "Version mismatch")
        archive(out / (prefix + "-" + target + ".zip"), prefix, root, docs, binary)
        print(target, "PASS", flush=True)
    bom = dict(bomFormat="CycloneDX", specVersion="1.5", version=1,
               metadata=dict(component=component("bridge", "renderbus-mcp", version,
                                                 "application", "Apache-2.0")),
               components=[component("go", "Go standard library and runtime", go,
                                     "library", "BSD-3-Clause")],
               dependencies=[dict(ref="bridge", dependsOn=["go"]), dict(ref="go", dependsOn=[])])
    (out / "sbom.cdx.json").write_bytes((json.dumps(bom, indent=2)+"\n").encode())
    sums = "".join(f"{digest(p)}  {p.name}\n" for p in sorted(out.iterdir()))
    (out / "SHA256SUMS").write_bytes(sums.encode("ascii"))
    for line in sums.splitlines():
        expected, name = line.split()
        require(digest(out / name) == expected, "Checksum mismatch")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    files, version, go = inspect(ROOT)
    if args.check:
        return
    dest = ROOT / "dist" / version
    require(not dest.exists() and dest.resolve() == dest, "Use a clean output path")
    dest.parent.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=dest.parent) as tmp:
        stage = Path(tmp)
        out = stage / "artifacts"
        out.mkdir()
        build(stage, out, files, version, go)
        out.rename(dest)
    print("Verified", dest)


if __name__ == "__main__":
    main()
