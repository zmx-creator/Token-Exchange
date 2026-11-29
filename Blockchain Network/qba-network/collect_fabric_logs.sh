#!/bin/bash

# root directory for the collected logs
LOG_DIR="./fabric_logs_$(date +%Y%m%d_%H%M%S)"
mkdir -p $LOG_DIR

# nodes whose logs are collected
ORDERERS=(
    "orderer0.example.com"
    "orderer1.example.com"
    "orderer2.example.com"
    "orderer3.example.com"
    "orderer4.example.com"
)
PEERS=(
    "peer0.org1.example.com"
)

# collect orderer logs
echo "Collecting orderer logs..."
for orderer in "${ORDERERS[@]}"; do
    if docker ps | grep -q "$orderer"; then
        echo "Saving logs for $orderer..."
        docker logs $orderer > $LOG_DIR/${orderer}.log 2>&1
    else
        echo "WARNING: Container $orderer is not running!"
    fi
done

# collect peer logs
echo "Collecting peer logs..."
for peer in "${PEERS[@]}"; do
    if docker ps | grep -q "$peer"; then
        echo "Saving logs for $peer..."
        docker logs $peer > $LOG_DIR/${peer}.log 2>&1
    else
        echo "WARNING: Container $peer is not running!"
    fi
done

# collect log files inside the container when present
echo "Copying internal log files..."
for node in "${ORDERERS[@]}" "${PEERS[@]}"; do
    if docker ps | grep -q "$node"; then
# check for log files inside the container
        if docker exec $node sh -c '[ -d /var/hyperledger/logs ]'; then
            mkdir -p $LOG_DIR/$node
            docker cp $node:/var/hyperledger/logs/ $LOG_DIR/$node/
        fi
    fi
done

# package the logs
echo "Compressing logs..."
tar -czvf fabric_logs.tar.gz $LOG_DIR

echo "Log collection complete!"
echo "All logs saved to: $LOG_DIR"
echo "Compressed archive: fabric_logs.tar.gz"
