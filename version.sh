#!/usr/bin/env sh
script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd) || exit 1
local_version=$(tr -d '\r\n' < "$script_dir/version.txt") || exit 1
if ! remote_version=$(curl -fsSL --max-time 10 https://raw.githubusercontent.com/Asice-Cloud/tz-gin-template/master/version.txt); then
  echo "Could not read the upstream version." >&2
  exit 1
fi
remote_version=$(printf '%s' "$remote_version" | tr -d '\r\n')
if [ -z "$local_version" ] || [ -z "$remote_version" ]; then
  echo "The local or remote version file is empty." >&2
  exit 1
fi

if [ "$local_version" = "$remote_version" ]; then
  printf 'Local version matches upstream (%s).\n' "$local_version"
else
  printf 'Versions differ (local %s, upstream %s).\n' "$local_version" "$remote_version"
fi
