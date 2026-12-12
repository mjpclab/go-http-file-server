#!/bin/bash

source "$root"/lib.bash

"$ghfs" -l 3003 -r "$fs"/vhost1/hello -a :/alias:"$fs"/vhost1/yes -E '' &
sleep 0.05 # wait server ready

status=$(curl_get_status 'http://127.0.0.1:3003/%5c..%5cworld%5cindex.txt')
assert "$status" '404'

status=$(curl_get_status 'http://127.0.0.1:3003/sub%5c..%5c..%5cworld%5cindex.txt')
assert "$status" '404'

status=$(curl_get_status 'http://127.0.0.1:3003/alias/%5c..%5cgo%5cindex.txt')
assert "$status" '404'

jobs -p | xargs kill &> /dev/null
