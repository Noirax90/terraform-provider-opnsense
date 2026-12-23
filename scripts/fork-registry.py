#!/usr/bin/env python3
"""Static OpenTofu provider registry for the Noirax90 fork, served by GitHub
Pages at https://registry.gri.io (provider registry protocol v1):

  /.well-known/terraform.json                          service discovery
  /v1/providers/noirax90/opnsense/versions             every signed release
  /v1/providers/noirax90/opnsense/<v>/download/<os>/<arch>

Built from the fork's GitHub releases: each v*-noirax.* release with a
SHA256SUMS and its .sig is listed; the archives stay on GitHub releases.

  GITHUB_TOKEN=... GITHUB_REPOSITORY=Noirax90/terraform-provider-opnsense \\
    scripts/fork-registry.py _site
"""
import json
import os
import sys
import urllib.request

NAMESPACE, TYPE = "noirax90", "opnsense"
PROJECT = "terraform-provider-opnsense"
KEY_FILE = os.path.join(os.path.dirname(__file__), "..", "fork-signing-key.asc")
KEY_ID = "15DBA43427B03692"  # last 16 hex digits of C3DD9B3C8AD144F2DE9D7ADA15DBA43427B03692


def api(url):
    req = urllib.request.Request(url, headers={"Accept": "application/vnd.github+json",
                                               "Authorization": "Bearer " + os.environ["GITHUB_TOKEN"]})
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.load(r)


def fetch(url):
    with urllib.request.urlopen(url, timeout=60) as r:
        return r.read().decode()


def write(root, path, data):
    p = os.path.join(root, path)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "w") as f:
        json.dump(data, f, indent=2)


def main(root):
    repo = os.environ["GITHUB_REPOSITORY"]
    armor = open(KEY_FILE).read()
    protocols = json.load(open(os.path.join(os.path.dirname(KEY_FILE), "terraform-registry-manifest.json")))["metadata"]["protocol_versions"]
    versions = []
    for rel in api("https://api.github.com/repos/%s/releases?per_page=100" % repo):
        tag = rel["tag_name"]
        if rel["draft"] or "-noirax." not in tag:
            continue
        ver = tag.lstrip("v")
        assets = {a["name"]: a["browser_download_url"] for a in rel["assets"]}
        sums_name = "%s_%s_SHA256SUMS" % (PROJECT, ver)
        if sums_name not in assets or sums_name + ".sig" not in assets:
            print("skip %s: not signed" % tag)
            continue
        sums = dict(reversed(line.split()) for line in fetch(assets[sums_name]).splitlines() if line.strip())
        platforms = []
        for name, sha in sorted(sums.items()):
            if not name.endswith(".zip"):
                continue
            os_, arch = name[:-4].rsplit("_", 2)[-2:]
            platforms.append({"os": os_, "arch": arch})
            write(root, "v1/providers/%s/%s/%s/download/%s/%s" % (NAMESPACE, TYPE, ver, os_, arch), {
                "protocols": protocols,
                "os": os_,
                "arch": arch,
                "filename": name,
                "download_url": assets[name],
                "shasums_url": assets[sums_name],
                "shasums_signature_url": assets[sums_name + ".sig"],
                "shasum": sha,
                "signing_keys": {"gpg_public_keys": [{"key_id": KEY_ID, "ascii_armor": armor}]},
            })
        versions.append({"version": ver, "protocols": protocols, "platforms": platforms})
        print("listed %s: %s" % (ver, ", ".join("%(os)s_%(arch)s" % p for p in platforms)))
    if not versions:
        sys.exit("no signed releases to list")
    write(root, "v1/providers/%s/%s/versions" % (NAMESPACE, TYPE), {"versions": versions})
    write(root, ".well-known/terraform.json", {"providers.v1": "/v1/providers/"})


if __name__ == "__main__":
    main(sys.argv[1])
