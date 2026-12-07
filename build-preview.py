"""Build and verify the Windows x64 native preview without local runtime data."""
import argparse
import hashlib
import json
import os
import pathlib
import platform
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile
from qa.installer import build_installer

ROOT = pathlib.Path(__file__).resolve().parent
VERSION_RE = r"[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?"
SCENES = ["ai-settings", "ai-beta-off", "ai-generate", "ai-preview", "ai-diagnose", "restore", "update", "release-notes", "settings", "history", "math", "math-exam", "media", "media-exam", "share", "share-card", "empty", "unselected", "multi", "judge", "fill", "short", "selected", "correct", "wrong", "wrong-library", "wrong-clear", "exam-resume", "import-preview", "mistake-note", "important", "exam", "exam-result", "exam-setup", "exam-setup-empty", "many-banks"]


def build_version(value):
    if not value:
        value = re.search(r'Version\s*=\s*"([^"]+)"', (ROOT / "internal/buildinfo/version.go").read_text(encoding="utf-8")).group(1)
    value = value.removeprefix("v")
    if not re.fullmatch(VERSION_RE, value):
        raise ValueError("Expected a version such as 0.1.0 or 0.1.0-preview.3")
    return value


def run(args, cwd, env, capture=False):
    print(" ".join(map(str, args)), flush=True)
    return subprocess.run(list(map(str, args)), cwd=cwd, env=env, check=True,
                          stdout=subprocess.PIPE if capture else None, text=capture, encoding="utf-8" if capture else None)


def module_licenses(module_root, target, env):
    data = run(["go", "list", "-m", "-json", "all"], module_root, env, capture=True).stdout
    decoder = json.JSONDecoder()
    while data.strip():
        data = data.lstrip()
        module, pos = decoder.raw_decode(data)
        data = data[pos:]
        actual = module.get("Replace", module)
        directory = actual.get("Dir")
        if not directory or module.get("Main"):
            continue
        dest = target / module["Path"].replace("/", "_")
        for item in pathlib.Path(directory).iterdir():
            if item.is_file() and (item.name.upper().startswith(("LICENSE", "COPYING", "NOTICE")) or item.name == "STIXTwoMath-OFL.txt"):
                dest.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(item, dest / item.name)


def build(stage, distribution, version, env, installer=False, iscc=None):
    for name in ("cmd", "internal"):
        shutil.copytree(ROOT / name, stage / name)
    for name in ("go.mod", "go.sum"):
        shutil.copy2(ROOT / name, stage / name)
    for name in ("testdata", "third_party", "resources"):
        shutil.copytree(ROOT / name, stage / name)
    # Resize the complete artwork directly for every DPI size; resource packaging must not resize these frames.
    run(["go", "run", "./qa/icons", stage / "resources/Quesora.icon/Assets/icon-source.png", stage / "resources/icon.png", stage / "internal/assets/resources/app-icon.png", stage / "resources/icon-frames"], ROOT, env)
    gofiles = sorted((stage / "cmd").rglob("*.go")) + sorted((stage / "internal").rglob("*.go"))
    unformatted = run(["gofmt", "-l", *gofiles], stage, env, capture=True).stdout.strip()
    if unformatted:
        raise RuntimeError("Run gofmt on:\n" + unformatted)
    run(["go", "mod", "download"], stage, env)
    run(["go", "mod", "verify"], stage, env)
    run(["go", "test", "-count=1", "./..."], stage, env)
    run(["go", "tool", "mygo", "vet", "."], stage, env)
    resource_module = ROOT / "qa" / "winres"
    run(["go", "mod", "download"], resource_module, env)
    run(["go", "mod", "verify"], resource_module, env)
    run(["go", "run", ".", stage / "resources/icon-frames", stage / "cmd/quesora/quesora_windows_amd64.syso", stage / "quesora.ico"], resource_module, env)
    out = ROOT / "build"
    out.mkdir(exist_ok=True)
    executable = out / "QuesoraNativePreview.exe"
    flags = "-s -w -H=windowsgui -X github.com/ispacewang/quesora-native/internal/buildinfo.Version=" + version
    run(["go", "build", "-trimpath", "-ldflags", flags, "-o", executable, "./cmd/quesora"], stage, env)
    run([sys.executable, ROOT / "qa" / "verify_executable.py", executable, stage / "resources/icon-frames"], ROOT, env)
    scenes = [("light", []), ("dark", ["-dark"]), ("upload", ["-show-upload"]),
              ("exam-setup-dark", ["-scene", "exam-setup", "-dark"]),
              ("many-banks-dark", ["-scene", "many-banks", "-dark"]),
              ("history-dark", ["-scene", "history", "-dark"]),
              ("mistake-note-dark", ["-scene", "mistake-note", "-dark"]),
              ("settings-dark", ["-scene", "settings", "-dark"]), ("ai-settings-dark", ["-scene", "ai-settings", "-dark"])]
    scenes += [("rounded", ["-rounded"]), ("rounded-dark", ["-rounded", "-dark"]),
               ("wrong-rounded", ["-scene", "wrong", "-rounded"]), ("wrong-rounded-dark", ["-scene", "wrong", "-rounded", "-dark"]),
               ("settings-rounded", ["-scene", "settings", "-rounded"]),
               ("settings-rounded-dark", ["-scene", "settings", "-rounded", "-dark"]),
               ("exam-setup-rounded", ["-scene", "exam-setup", "-rounded"]),
               ("ai-generate-rounded", ["-scene", "ai-generate", "-rounded"]),
               ("mistake-note-rounded", ["-scene", "mistake-note", "-rounded"])]
    scenes += [(name, ["-scene", name]) for name in SCENES]
    for name, args in scenes:
        run([executable, "-snapshot", out / ("preview-" + name + ".png"), *args], stage, env)
    shutil.copy2(executable, distribution / executable.name)
    for name in ("LICENSE", "NOTICE", "CHANGELOG.md"):
        shutil.copyfile(ROOT / name, distribution / name)
    licenses = distribution / "licenses"
    licenses.mkdir()
    for module_root in (stage, resource_module):
        module_licenses(module_root, licenses, env)
    installer_license = licenses / "Inno-Setup"
    installer_license.mkdir()
    shutil.copyfile(ROOT / "packaging/INNO-LICENSE.txt", installer_license / "LICENSE.txt")
    ai_license = licenses / "Lobe-Icons"
    ai_license.mkdir()
    shutil.copyfile(ROOT / "resources/providers/LICENSE.txt", ai_license / "LICENSE.txt")
    font_license = licenses / "Noto-Sans-SC"
    font_license.mkdir()
    for name in ("LICENSE.txt", "OFL.txt"):
        shutil.copyfile(ROOT / "resources" / "fonts" / name, font_license / name)
    release = out / "release"
    release.mkdir(exist_ok=True)
    prefix = "QuesoraNative-" + version
    release_exe = release / (prefix + "-windows-x64.exe")
    release_zip = release / (prefix + "-windows-x64.zip")
    shutil.copy2(executable, release_exe)
    with zipfile.ZipFile(release_zip, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as archive:
        for item in sorted(distribution.rglob("*")):
            if item.is_file():
                archive.write(item, item.relative_to(distribution))
    # Only the freshly assembled distribution is archived; no local DB/caches.
    with zipfile.ZipFile(release_zip) as archive:
        for name in archive.namelist():
            if name.split("/", 1)[0].casefold() in {"doc", "docs", "readme.md"}:
                raise RuntimeError("Repository documentation in release ZIP: " + name)
            if name.lower().endswith((".db", ".sqlite", ".log", ".pem", ".key")) or name.startswith(("data/", ".")):
                raise RuntimeError("Unexpected archive member: " + name)
    shutil.copy2(release_zip, out / "QuesoraNativePreview-windows-x64.zip")
    artifacts = [release_exe, release_zip]
    if installer:
        artifacts.append(build_installer(ROOT, distribution, version, stage / "quesora.ico", release, iscc))
    checksum = release / (prefix + "-SHA256SUMS.txt")
    checksum.write_text("".join(hashlib.sha256(p.read_bytes()).hexdigest() + "  " + p.name + "\n" for p in artifacts), encoding="utf-8", newline="\n")
    report = {"version": version, "artifacts": [{"name": p.name, "bytes": p.stat().st_size} for p in [*artifacts, checksum]]}
    (out / "release-report.json").write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    if os.environ.get("GITHUB_OUTPUT"):
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            output.write("version=" + version + "\n")
    for p in artifacts:
        print(p.name, round(p.stat().st_size / 1048576, 2), "MiB", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", help="Override the source version (v prefix accepted)")
    parser.add_argument("--installer", action="store_true", help="Also compile the upgradeable Windows installer")
    parser.add_argument("--iscc", help="Path to Inno Setup ISCC.exe")
    args = parser.parse_args()
    if platform.system() != "Windows":
        parser.error("Build on Windows x64; this script also runs the produced EXE for snapshot checks")
    tag = os.environ.get("GITHUB_REF_NAME") if os.environ.get("GITHUB_REF_TYPE") == "tag" else None
    version = build_version(args.version or tag)
    env = os.environ.copy()
    env.update({"CGO_ENABLED": "0", "GOOS": "windows", "GOARCH": "amd64"})
    cache = ROOT / ".preview-build"
    cache.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="release-", dir=cache) as directory:
        workspace = pathlib.Path(directory)
        stage, distribution = workspace / "source", workspace / "distribution"
        stage.mkdir()
        distribution.mkdir()
        build(stage, distribution, version, env, args.installer, args.iscc)


if __name__ == "__main__":
    main()
