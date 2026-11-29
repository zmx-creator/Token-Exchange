#!/bin/bash

# change to the working directory
cd ~/fabric-sample/qba-network

# disable Go modules and use GOPATH mode
export GO111MODULE=off

# stop the network
echo "关闭网络"
sudo ./scripts/utils.sh down

# generate the channel artifacts
echo "生成相应的网络配置文件"
./scripts/gen.sh

# start the network
echo "启动网络"
./scripts/utils.sh up

# show peer0 logs
echo "查看peer0的日志"
docker logs peer0.org1.example.com

# show orderer0 logs
echo "查看orderer0的日志"
docker logs orderer0.example.com

echo "所有操作已完成！"
