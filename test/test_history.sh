#!/bin/bash

echo "=== Testing Message History ==="

# Start server
../TCPChat 2525 &
SERVER_PID=$!
sleep 2

# Client 1 sends some messages first
(
    echo "HistoryClient1"
    sleep 1
    echo "First message"
    sleep 1
    echo "Second message"
    sleep 2
) | nc localhost 2525 > /dev/null &
CLIENT1_PID=$!

sleep 4

# Client 2 joins later and should see history
(
    echo "HistoryClient2"
    sleep 2
) | nc localhost 2525 > history_test.txt &
CLIENT2_PID=$!

sleep 4

# Kill processes
kill $SERVER_PID $CLIENT1_PID $CLIENT2_PID 2>/dev/null

echo "New client sees message history:"
cat history_test.txt

# Cleanup
rm -f history_test.txt
