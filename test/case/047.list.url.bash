#!/bin/bash

src="$fs"/uploaded/1/list-url.tmp

cleanup() {
	rm -rf "$src"
}

source "$root"/lib.bash

cleanup
mkdir -p "$src"/'sub dir'
echo -n 'inner' > "$src"/'sub dir'/'in?.txt'
mkdir -p "$src"/'q?d'
echo -n 'g' > "$src"/'q?d'/g.txt
for name in 'a?b.txt' 'e f.txt' '100%.txt' 'x#y.txt' '中文.txt'; do
	echo -n "$name" > "$src/$name"
done

"$ghfs" -l 3003 -r "$src" -E '' &
sleep 0.05 # wait server ready

list=$(curl_get_body -H 'accept: application/json' 'http://127.0.0.1:3003/')

url_of() {
	jq -r --arg name "$1" '.subItems[] | select(.name == $name) | .url' <<< "$list"
}

assert "$(url_of 'a?b.txt')" './a%3Fb.txt'
assert "$(url_of 'e f.txt')" './e%20f.txt'
assert "$(url_of '100%.txt')" './100%25.txt'
assert "$(url_of 'x#y.txt')" './x%23y.txt'
assert "$(url_of '中文.txt')" './%E4%B8%AD%E6%96%87.txt'
assert "$(url_of 'sub dir')" './sub%20dir/'

for name in 'a?b.txt' 'e f.txt' '100%.txt' 'x#y.txt' '中文.txt'; do
	content=$(curl_get_body "http://127.0.0.1:3003/$(url_of "$name")")
	assert "$content" "$name"
done

subList=$(curl_get_body -H 'accept: application/json' 'http://127.0.0.1:3003/sub%20dir/')
assert "$(jq -r '.subItems[0].url' <<< "$subList")" './in%3F.txt'

# without tail slash, urls are relative to parent directory
subList=$(curl_get_body -H 'accept: application/json' 'http://127.0.0.1:3003/sub%20dir')
assert "$(jq -r '.subItemPrefix' <<< "$subList")" './sub%20dir/'
subUrl=$(jq -r '.subItems[0].url' <<< "$subList")
assert "$subUrl" './sub%20dir/in%3F.txt'
assert "$(curl_get_body "http://127.0.0.1:3003/$subUrl")" 'inner'

(curl_get_body 'http://127.0.0.1:3003/q%3Fd' | grep -q -F 'href="./q%3Fd/g.txt"') ||
	fail "html link of sub dir item is not escaped"

item=$(jq -r '.item.url' <<< "$list")
assert "$item" 'null'

cleanup
jobs -p | xargs kill &> /dev/null
