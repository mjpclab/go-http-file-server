#!/bin/bash

cleanup() {
	rm -rf "$fs"/uploaded/[12]/*.tmp
}

source "$root"/lib.bash

json_post() {
	curl -s -k -X POST -H 'accept: application/json' -w ' %{http_code}' "$@"
}

"$ghfs" -l 3003 -r "$fs"/uploaded --upload /1 --mkdir /1 --delete /1 -E '' &
sleep 0.05 # wait server ready
cleanup

# permission denied

result=$(json_post -F 'file=@/dev/null;filename=denied.tmp' 'http://127.0.0.1:3003/2/?upload')
assert "$result" '{"success":false} 403'
[ -e "$fs"/uploaded/2/denied.tmp ] && fail "/2/denied.tmp should not be uploaded"

result=$(json_post -d 'name=denied.tmp' 'http://127.0.0.1:3003/2/?mkdir')
assert "$result" '{"success":false} 403'
[ -e "$fs"/uploaded/2/denied.tmp ] && fail "/2/denied.tmp should not be created"

echo -n 'uploaded/2/kept.tmp' > "$fs"/uploaded/2/kept.tmp
result=$(json_post -d 'name=kept.tmp' 'http://127.0.0.1:3003/2/?delete')
assert "$result" '{"success":false} 403'
[ -e "$fs"/uploaded/2/kept.tmp ] || fail "/2/kept.tmp should not be deleted"

status=$(curl_post_status -d 'name=denied.tmp' 'http://127.0.0.1:3003/2/?mkdir')
assert "$status" '403'

# directory not found

result=$(json_post -F 'file=@/dev/null;filename=x.tmp' 'http://127.0.0.1:3003/1/nodir/?upload')
assert "$result" '{"success":false} 404'

result=$(json_post -d 'name=x.tmp' 'http://127.0.0.1:3003/1/nodir/?mkdir')
assert "$result" '{"success":false} 404'
[ -e "$fs"/uploaded/1/nodir ] && fail "/1/nodir should not be created"

status=$(curl_post_status -d 'name=x.tmp' 'http://127.0.0.1:3003/1/nodir/?delete')
assert "$status" '404'

result=$(curl -s -H 'accept: application/json' -w ' %{http_code}' 'http://127.0.0.1:3003/1/nodir/?mkdir')
assert "$result" '{"success":false} 404'

# method not allowed

result=$(curl -s -H 'accept: application/json' -w ' %{http_code}' 'http://127.0.0.1:3003/1/?mkdir&name=get.tmp')
assert "$result" '{"success":false} 405'
[ -e "$fs"/uploaded/1/get.tmp ] && fail "/1/get.tmp should not be created"

status=$(curl_get_status 'http://127.0.0.1:3003/1/?mkdir&name=get.tmp')
assert "$status" '405'

for accept in 'application/json' 'text/html'; do
	(curl_get_header -H "accept: $accept" 'http://127.0.0.1:3003/1/?mkdir' | grep -q -i '^allow: POST') ||
		fail "allow header missing for $accept"
done

# missing name field

result=$(json_post -F 'name=multipart.tmp' 'http://127.0.0.1:3003/1/?mkdir')
assert "$result" '{"success":false} 400'
[ -e "$fs"/uploaded/1/multipart.tmp ] && fail "/1/multipart.tmp should not be created"

result=$(json_post 'http://127.0.0.1:3003/1/?mkdir')
assert "$result" '{"success":false} 400'

echo -n 'uploaded/1/kept.tmp' > "$fs"/uploaded/1/kept.tmp
result=$(json_post -F 'name=kept.tmp' 'http://127.0.0.1:3003/1/?delete')
assert "$result" '{"success":false} 400'
[ -e "$fs"/uploaded/1/kept.tmp ] || fail "/1/kept.tmp should not be deleted"

result=$(json_post 'http://127.0.0.1:3003/1/?delete')
assert "$result" '{"success":false} 400'

status=$(curl_post_status -F 'name=multipart.tmp' 'http://127.0.0.1:3003/1/?mkdir')
assert "$status" '400'

status=$(curl_post_status -F 'name=kept.tmp' 'http://127.0.0.1:3003/1/?delete')
assert "$status" '400'
[ -e "$fs"/uploaded/1/kept.tmp ] || fail "/1/kept.tmp should not be deleted"

# malformed form body

result=$(json_post -d 'name=%zz' 'http://127.0.0.1:3003/1/?mkdir')
assert "$result" '{"success":false} 400'

# empty name value from browser form is still a no-op

status=$(curl_post_status -d 'name=' 'http://127.0.0.1:3003/1/?mkdir')
assert "$status" '302'

status=$(curl_post_status -d 'name=' 'http://127.0.0.1:3003/1/?delete')
assert "$status" '302'

result=$(json_post -d 'name=' 'http://127.0.0.1:3003/1/?mkdir')
assert "$result" '{"success":true} 200'

# valid

result=$(json_post -d 'name=created.tmp' 'http://127.0.0.1:3003/1/?mkdir')
assert "$result" '{"success":true} 200'
[ -d "$fs"/uploaded/1/created.tmp ] || fail "/1/created.tmp should be created"

result=$(json_post -d 'name=kept.tmp' 'http://127.0.0.1:3003/1/?delete')
assert "$result" '{"success":true} 200'
[ -e "$fs"/uploaded/1/kept.tmp ] && fail "/1/kept.tmp should be deleted"

cleanup
jobs -p | xargs kill &> /dev/null
