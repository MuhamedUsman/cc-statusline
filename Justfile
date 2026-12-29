set minimum-version := '1.58.0'
set script-interpreter := ['bash', '-euo', 'pipefail']
set positional-arguments
set default-script
set default-list
set dotenv-load
set lazy

release tag:
    git push origin main
    git tag -s "$1" -m "$1"
    git push origin "$1"
    GITHUB_TOKEN=$(gh auth token) \
        goreleaser release --clean \
        --release-header-tmpl ./.release/header.md \
        --release-footer-tmpl ./.release/footer.md
