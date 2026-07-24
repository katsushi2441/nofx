#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
set -a
. /home/kojima/work/aixec/.env
set +a

remote="/web/nofx_exbridge_jp"
files=(
  index.html
  nofx.html
  sitemap.xml
  robots.txt
  assets/site.css
  assets/nofx.svg
  assets/ogp.png
  assets/dashboard-page.png
  assets/kurage-crypto-brain-icon.png
)

for file in "${files[@]}"; do
  curl --fail --ftp-create-dirs -T "landing/$file" \
    "ftp://${FTP_USER}:${FTP_PASS}@${FTP_HOST}${remote}/$file"
  echo "deployed landing/$file"
done

echo "https://nofx.exbridge.jp/"
