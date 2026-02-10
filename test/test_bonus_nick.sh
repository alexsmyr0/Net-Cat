#!/bin/bash

echo "=== Testing Name Change Feature ==="

# Start server
../TCPChat 2525 &
SERVER_PID=$!
sleep 2

# Test client with name change
(
    echo "OriginalName"
    sleep 1
    echo "/nick NewName"
    sleep 1
    echo "Hello with new name!"
    sleep 2
) | nc localhost 2525 > nick_test.txt &
CLIENT_PID=$!

# Second client to see the name change notification
(
    sleep 2
    echo "Observer"
    sleep 3
) | nc localhost 2525 > observer_test.txt &
OBSERVER_PID=$!

sleep 6

# Kill processes
kill $SERVER_PID $CLIENT_PID $OBSERVER_PID 2>/dev/null

echo "Client with name change:"
cat nick_test.txt
echo -e "\n===================\n"
echo "Observer client (should see name change notification):"
cat observer_test.txt

# Cleanup
rm -f nick_test.txt observer_test.txt
