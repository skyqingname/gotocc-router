#!/usr/bin/env python3
"""Generate the Go release-channel constants from the root configuration."""

from __future__ import annotations

import argparse
import json
import re
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / "release-channel.json"
TARGET = ROOT / "backend/internal/releasechannel/channel_gen.go"
INSTALLER = ROOT / "deploy/install.sh"
CHANNEL_TEXT_FILES = (
    ROOT / "Dockerfile",
    ROOT / "README.md",
    ROOT / "README_CN.md",
    ROOT / "README_JA.md",
    ROOT / "deploy/CLOUDFLARE_IP_ACCESS_CONTROL_CN.md",
    ROOT / "deploy/DOCKER.md",
    ROOT / "deploy/Dockerfile",
    ROOT / "deploy/README.md",
    ROOT / "deploy/docker-deploy.sh",
    ROOT / "deploy/sub2api.service",
    ROOT / "deploy/config.example.yaml",
    ROOT / "docs/ADMIN_PAYMENT_INTEGRATION_API.md",
    ROOT / "frontend/src/components/admin/AdminComplianceDialog.vue",
    ROOT / "frontend/src/components/layout/AppHeader.vue",
    ROOT / "frontend/src/stores/adminCompliance.ts",
    ROOT / "frontend/src/views/KeyUsageView.vue",
    ROOT / "frontend/src/views/admin/SettingsView.vue",
    ROOT / "frontend/src/views/admin/__tests__/SettingsView.spec.ts",
)
CHANNEL_IMAGE_FILES = (
    ROOT / "deploy/.env.example",
    ROOT / "deploy/docker-compose.yml",
    ROOT / "deploy/docker-compose.local.yml",
    ROOT / "deploy/docker-compose.standalone.yml",
)
REPOSITORY_RE = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")
VERSION_RE = re.compile(r"^v\d+\.\d+\.\d+\+custom\.\d{3}$")
OWNED_VERSION_RE = re.compile(r"^\d+\.\d+\.\d+\+custom\.\d{3}$")
RUNTIME_PATH_RE = re.compile(r"^[A-Za-z0-9_.-]+(?:/[A-Za-z0-9_.-]+)*$")


def parse_version(value: str, *, label: str) -> tuple[int, int, int, int]:
    match = (VERSION_RE if value.startswith("v") else OWNED_VERSION_RE).fullmatch(value)
    if match is None:
        raise ValueError(f"{label} must use X.Y.Z+custom.NNN")
    version = value.removeprefix("v")
    base, custom = version.split("+custom.", 1)
    major, minor, patch = (int(part) for part in base.split("."))
    iteration = int(custom)
    if iteration <= 0:
        raise ValueError(f"{label} custom iteration must be greater than zero")
    return major, minor, patch, iteration


def quoted(value: str) -> str:
    return json.dumps(value, ensure_ascii=True)


def load_config() -> dict[str, object]:
    data = json.loads(SOURCE.read_text(encoding="utf-8"))
    required_keys = {
        "release_repository",
        "release_image",
        "upstream_repository",
        "upstream_baseline",
        "runtime_files",
    }
    if set(data) != required_keys:
        raise ValueError(
            "release-channel.json keys must be exactly: "
            + ", ".join(sorted(required_keys))
        )

    for key in ("release_repository", "upstream_repository"):
        value = data[key]
        if not isinstance(value, str) or REPOSITORY_RE.fullmatch(value) is None:
            raise ValueError(f"{key} must be an owner/repository name")

    image = data["release_image"]
    if not isinstance(image, str) or not image.startswith("ghcr.io/"):
        raise ValueError("release_image must be a ghcr.io image name")

    baseline = data["upstream_baseline"]
    if not isinstance(baseline, str) or VERSION_RE.fullmatch(baseline) is None:
        raise ValueError("upstream_baseline must use vX.Y.Z+custom.NNN")
    owned_path = ROOT / "backend/cmd/server/VERSION"
    if not owned_path.exists():
        raise ValueError("backend/cmd/server/VERSION is missing")
    owned = owned_path.read_text(encoding="utf-8").strip()
    owned_version = parse_version(owned, label="backend/cmd/server/VERSION")
    baseline_version = parse_version(baseline, label="upstream_baseline")
    if owned_version < baseline_version:
        raise ValueError(
            "owned version " + owned + " is lower than upstream baseline " + baseline
            + "; update backend/cmd/server/VERSION before generating release channel"
        )

    runtime_files = data["runtime_files"]
    if not isinstance(runtime_files, list) or not runtime_files:
        raise ValueError("runtime_files must be a non-empty list")
    seen: set[str] = set()
    for item in runtime_files:
        if not isinstance(item, dict) or set(item) != {"path", "required"}:
            raise ValueError("each runtime file needs only path and required")
        path = item["path"]
        required = item["required"]
        if not isinstance(path, str) or RUNTIME_PATH_RE.fullmatch(path) is None:
            raise ValueError(f"invalid runtime file path: {path!r}")
        if any(part in {".", ".."} for part in path.split("/")):
            raise ValueError(f"runtime file path contains a dot segment: {path}")
        if path in seen:
            raise ValueError(f"duplicate runtime file path: {path}")
        if not isinstance(required, bool):
            raise ValueError(f"runtime file required flag must be boolean: {path}")
        seen.add(path)

    if "release-channel.json" not in seen:
        raise ValueError("runtime_files must include release-channel.json")
    return data


def render(data: dict[str, object]) -> str:
    runtime_rows = "\n".join(
        "\t{Path: %s, Required: %s},"
        % (quoted(item["path"]), str(item["required"]).lower())
        for item in data["runtime_files"]  # type: ignore[union-attr]
    )
    return f'''// Code generated by tools/generate_release_channel.py; DO NOT EDIT.

package releasechannel

const (
\tReleaseRepository  = {quoted(data["release_repository"])}
\tReleaseImage       = {quoted(data["release_image"])}
\tUpstreamRepository = {quoted(data["upstream_repository"])}
\tUpstreamBaseline   = {quoted(data["upstream_baseline"])}
\tPricingManifestURL = "https://github.com/" + ReleaseRepository + "/releases/latest/download/model-pricing-manifest.json"
)

type RuntimeFile struct {{
\tPath     string
\tRequired bool
}}

var RuntimeFiles = []RuntimeFile{{
{runtime_rows}
}}
'''


def installer_block(data: dict[str, object]) -> str:
    return (
        "# BEGIN GENERATED RELEASE CHANNEL\n"
        f'GITHUB_REPO={quoted(data["release_repository"])}\n'
        "# END GENERATED RELEASE CHANNEL"
    )


def render_installer(data: dict[str, object]) -> str:
    text = INSTALLER.read_text(encoding="utf-8")
    updated, replacements = re.subn(
        r"# BEGIN GENERATED RELEASE CHANNEL\n.*?\n# END GENERATED RELEASE CHANNEL",
        installer_block(data),
        text,
        flags=re.DOTALL,
    )
    if replacements != 1:
        raise ValueError("deploy/install.sh must contain one generated release-channel block")
    return updated


def render_channel_text(path: Path, data: dict[str, object]) -> str:
    repository = str(data["release_repository"])
    release_image = str(data["release_image"])
    return (
        path.read_text(encoding="utf-8")
        .replace(f"ghcr.io/{repository.lower()}", release_image)
        .replace("ghcr.io/luckykuang/sub2api-plus", release_image)
        .replace("LuckyKuang/sub2api-plus", repository)
        .replace("luckykuang/sub2api-plus", repository.lower())
    )


def render_channel_image(path: Path, data: dict[str, object]) -> str:
    return path.read_text(encoding="utf-8").replace(
        "ghcr.io/luckykuang/sub2api-plus", str(data["release_image"])
    )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()

    data = load_config()
    generated = render(data)
    installer = render_installer(data)
    channel_text = {path: render_channel_text(path, data) for path in CHANNEL_TEXT_FILES}
    channel_images = {path: render_channel_image(path, data) for path in CHANNEL_IMAGE_FILES}
    if args.check:
        if not TARGET.exists() or TARGET.read_text(encoding="utf-8") != generated:
            raise SystemExit(
                "generated release channel is stale; run: "
                "python3 tools/generate_release_channel.py"
            )
        if INSTALLER.read_text(encoding="utf-8") != installer:
            raise SystemExit(
                "generated installer release channel is stale; run: "
                "python3 tools/generate_release_channel.py"
            )
        stale = [
            str(path.relative_to(ROOT))
            for path, rendered in channel_text.items()
            if path.read_text(encoding="utf-8") != rendered
        ]
        stale.extend(
            str(path.relative_to(ROOT))
            for path, rendered in channel_images.items()
            if path.read_text(encoding="utf-8") != rendered
        )
        if stale:
            raise SystemExit(
                "release-channel documentation is stale: "
                + ", ".join(stale)
                + "; run: python3 tools/generate_release_channel.py"
            )
        return 0

    TARGET.parent.mkdir(parents=True, exist_ok=True)
    TARGET.write_text(generated, encoding="utf-8")
    INSTALLER.write_text(installer, encoding="utf-8")
    for path, rendered in channel_text.items():
        path.write_text(rendered, encoding="utf-8")
    for path, rendered in channel_images.items():
        path.write_text(rendered, encoding="utf-8")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except ValueError as exc:
        raise SystemExit(str(exc))
