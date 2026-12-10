<!-- AUTO_GENERATE_START -->
# Test if `regolith-desktop` is Installable

Test that `regolith-desktop` is installable on a target system given public key,
`apt` config line, and package(s) name (e.g. `regolith-session-sway`).
<!-- AUTO_GENERATE_END -->

## Usage

### Debian and Ubuntu

```yaml
- uses: regolith-linux/actions/test-desktop/<distro>/<codename>@main
  with:
    # apt-key-url is URL to public key of repository to import.
    #
    # Required.
    apt-key-url: "..."

    # apt-repo-line is the deb line to add to apt sources.
    #
    # Required.
    apt-repo-line: "..."

    # target-package is the space-separated name of packages to install.
    #
    # Required.
    target-package: "..."
```

### Fedora

Fedora actions live under `test-desktop/fedora/<release>` (`44`, `45`,
`rawhide`) and install from a COPR project and/or a dnf `.repo` file. After
installing, they run `rpm -V` on the target packages and `dnf check`.

```yaml
- uses: regolith-linux/actions/test-desktop/fedora/<release>@main
  with:
    # copr-repo is the COPR project to enable with `dnf copr enable`.
    # Set it to "" to skip it and use only repo-file-url.
    #
    # Optional. Default: "@regolith/regolith-unstable".
    copr-repo: "..."

    # repo-file-url is the URL of a dnf `.repo` file to add to
    # /etc/yum.repos.d. At least one of copr-repo and repo-file-url is needed.
    #
    # Optional.
    repo-file-url: "..."

    # target-package is the space-separated name of packages to install.
    #
    # Required.
    target-package: "..."
```

## Scenarios

```yaml
- uses: regolith-linux/actions/test-desktop/ubuntu/noble@main
  with:
    apt-key-url: http://archive.regolith-desktop.com/regolith.key
    apt-repo-line: "deb [arch=amd64] http://archive.regolith-desktop.com/ubuntu/unstable noble main"
    target-package: "regolith-desktop regolith-session-sway"
```

```yaml
- uses: regolith-linux/actions/test-desktop/fedora/45@main
  with:
    copr-repo: "@regolith/regolith-unstable"
    target-package: "regolith-desktop regolith-session-sway"
```

```yaml
- uses: regolith-linux/actions/test-desktop/fedora/44@main
  with:
    copr-repo: ""
    repo-file-url: https://copr.fedorainfracloud.org/coprs/g/regolith/regolith-testing/repo/fedora-44/group_regolith-regolith-testing-fedora-44.repo
    target-package: regolith-desktop
```
