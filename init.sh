#!/bin/sh

# start redis in background
redis-server --appendonly yes --requirepass mypass &

sleep 2

# set ค่าเริ่มต้น
redis-cli -a mypass SET curr_idx 0

wait
