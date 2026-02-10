#!/bin/bash

echo "=== Testing Client Disconnect ==="

# Start server
../TCPChat 2525 &
SERVER_PID=$!
sleep 2

# Start 3 clients
(
    echo "Client1"
    sleep 10  # Stay connected longer
) | nc localhost 2525 > client1_disconnect.txt &
CLIENT1_PID=$!

(
    echo "Client2"
    sleep 2   # Disconnect early
) | nc localhost 2525 > /dev/null &
CLIENT2_PID=$!

(
    echo "Client3"
    sleep 10  # Stay connected longer
) | nc localhost 2525 > client3_disconnect.txt &
CLIENT3_PID=$!

# Wait for all clients to connect
sleep 3

# Kill client2 to simulate disconnect
kill $CLIENT2_PID 2>/dev/null

# Wait to see disconnect notification
sleep 3

# Kill remaining processes
kill $SERVER_PID $CLIENT1_PID $CLIENT3_PID 2>/dev/null

echo "Client1 output (should see Client2 disconnect):"
cat client1_disconnect.txt
echo -e "\n===================\n"
echo "Client3 output (should see Client2 disconnect):"
cat client3_disconnect.txt

# Cleanup
rm -f client1_disconnect.txt client3_disconnect.txt
