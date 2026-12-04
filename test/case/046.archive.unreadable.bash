#!/bin/bash

src="$fs"/uploaded/1/archive-src.tmp

cleanup() {
	rm -rf "$src"
	rm -f "$fs"/downloaded/*.tmp
}

source "$root"/lib.bash

cleanup
mkdir -p "$src"
echo -n 'ok' > "$src"/ok.txt
ln -s nowhere "$src"/broken

"$ghfs" -l 3003 -r "$src" -A -a :/virt/sub/name:"$fs"/vhost1/hello -E '' &
sleep 0.05 # wait server ready

archive="$fs"/downloaded/unreadable.tar.tmp
curl_get_body 'http://127.0.0.1:3003/?tar' > "$archive"
list=$(tar -tf "$archive")
(grep -q '^ok.txt$' <<< "$list") || fail "ok.txt should in $(basename $archive)"
(grep -q '^broken' <<< "$list") && fail "broken symlink should not in $(basename $archive)"
(grep -q '^virt/sub/name/index.txt$' <<< "$list") || fail "virt/sub/name/index.txt should in $(basename $archive)"

archive="$fs"/downloaded/virtual.tar.tmp
curl_get_body 'http://127.0.0.1:3003/virt/?tar' > "$archive"
(tar -tf "$archive" | grep -q '^sub/name/index.txt$') || fail "sub/name/index.txt should in $(basename $archive)"

cleanup
jobs -p | xargs kill &> /dev/null
