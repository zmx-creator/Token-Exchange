#!/bin/bash

# change to the working directory
cd ~/go/src/github.com/hyperledger/fabric

# disable Go modules and use GOPATH mode
echo "正在禁用Go Modules，使用GOPATH模式..."
export GO111MODULE=off

# remove all docker images

# make clean
echo "正在执行make clean..."
make clean

# remove the old binaries
echo "正在删除旧二进制文件..."

rm /home/test/go/src/github.com/hyperledger/fabric/.build/bin/configtxgen
rm /home/test/go/src/github.com/hyperledger/fabric/.build/docker/bin/orderer

# build the orderer image
echo "正在编译orderer镜像..."
make orderer-docker

# build configtxgen
echo "正在编译configtxgen..."
make configtxgen

# replace the binaries
echo "正在替换二进制文件..."
cd /home/test/fabric-samples/bin
cp /home/test/go/src/github.com/hyperledger/fabric/.build/bin/configtxgen /home/test/fabric-samples/bin
cp /home/test/go/src/github.com/hyperledger/fabric/.build/docker/bin/orderer /home/test/fabric-samples/bin

echo "所有操作已完成！"
