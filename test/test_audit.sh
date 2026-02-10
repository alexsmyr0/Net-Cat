#!/bin/bash

echo "=== TCP Chat Audit Test ==="

# Test message broadcasting between clients
echo "Testing message broadcasting..."

# Start server
../TCPChat 2525 &
SERVER_PID=$!
sleep 2

# Test client 1 - send a message
(
    sleep 1
    echo "Client1"
    sleep 1
    echo "Hello from Client1!"
    sleep 2
) | nc localhost 2525 > client1_output.txt &
CLIENT1_PID=$!

# Test client 2 - receive the message
(
    sleep 2
    echo "Client2"
    sleep 3
) | nc localhost 2525 > client2_output.txt &
CLIENT2_PID=$!

# Wait for clients to finish
sleep 6

# Kill remaining processes
kill $SERVER_PID $CLIENT1_PID $CLIENT2_PID 2>/dev/null

echo "Client 1 output:"
cat client1_output.txt
echo -e "\n===================\n"
echo "Client 2 output:"
cat client2_output.txt

# Cleanup
rm -f client1_output.txt client2_output.txt
