#!/bin/sh

K=5

PEERROOT=/opt/gopath/src/github.com/hyperledger/fabric/peer/crypto/peerOrganizations
ORDEROOT=/opt/gopath/src/github.com/hyperledger/fabric/peer/crypto/ordererOrganizations

ORDERER0NODE=orderer0.example.com:6050
ORDERER1NODE=orderer1.example.com:6051
ORDERER2NODE=orderer2.example.com:6052
ORDERER3NODE=orderer3.example.com:6053
ORDERER4NODE=orderer4.example.com:6054

ORDERERNODE=${ORDERER1NODE}

# exchange organisation peers
EXCHANGEPEER0=peer0.exchange.example.com:7051
EXCHANGEPEER1=peer1.exchange.example.com:7053

# LP organisation peers
LPPEER0=peer0.lp.example.com:7055
LPPEER1=peer1.lp.example.com:7057

CHANNEL_NAME=mychannel

# chaincode name and version
TOKEN_CC_NAME="TokenManage"
TOKEN_CC_VERSION="1.0"
LIQUIDITY_CC_NAME="LiquidityPool"
LIQUIDITY_CC_VERSION="1.0"

# exchange organisation helpers
ExchangeOrg(){
    CORE_PEER_MSPCONFIGPATH=${PEERROOT}/exchange.example.com/users/Admin@exchange.example.com/msp
    CORE_PEER_ADDRESS=${EXCHANGEPEER0}
    CORE_PEER_LOCALMSPID="ExchangeMSP"
    echo "node now: peer0.exchange.example.com"
}

ExchangePeer1(){
    CORE_PEER_MSPCONFIGPATH=${PEERROOT}/exchange.example.com/users/Admin@exchange.example.com/msp
    CORE_PEER_ADDRESS=${EXCHANGEPEER1}
    CORE_PEER_LOCALMSPID="ExchangeMSP"
    echo "node now: peer1.exchange.example.com"
}

# LP organisation helpers
LPOrg(){
    CORE_PEER_MSPCONFIGPATH=${PEERROOT}/lp.example.com/users/Admin@lp.example.com/msp
    CORE_PEER_ADDRESS=${LPPEER0}
    CORE_PEER_LOCALMSPID="LPMSP"
    echo "node now: peer0.lp.example.com"
}

LPPeer1(){
    CORE_PEER_MSPCONFIGPATH=${PEERROOT}/lp.example.com/users/Admin@lp.example.com/msp
    CORE_PEER_ADDRESS=${LPPEER1}
    CORE_PEER_LOCALMSPID="LPMSP"
    echo "node now: peer1.lp.example.com"
}

InstallChannel() {
    ExchangeOrg
    peer channel create \
        -o ${ORDERERNODE} \
        -c ${CHANNEL_NAME} \
        -f ./channel-artifacts/channel.tx
    echo "channel created"
}

JoinChannel() {
# exchange peers join the channel
    ExchangeOrg
    peer channel join -b ${CHANNEL_NAME}.block
    echo "peer0.exchange.example.com join channel"

    ExchangePeer1
    peer channel join -b ${CHANNEL_NAME}.block
    echo "peer1.exchange.example.com join channel"

# LP peers join the channel
    LPOrg
    peer channel join -b ${CHANNEL_NAME}.block
    echo "peer0.lp.example.com join channel"

    LPPeer1
    peer channel join -b ${CHANNEL_NAME}.block
    echo "peer1.lp.example.com join channel"
}

AnchorUpdate() {
# exchange anchor peer update
    ExchangeOrg
    peer channel update \
        -o ${ORDERERNODE} \
        -c ${CHANNEL_NAME} \
        -f ./channel-artifacts/ExchangeMSPanchor.tx
    echo "exchange.example.com update anchor peer0.exchange.example.com"

# LP anchor peer update
    LPOrg
    peer channel update \
        -o ${ORDERERNODE} \
        -c ${CHANNEL_NAME} \
        -f ./channel-artifacts/LPMSPanchor.tx
    echo "lp.example.com update anchor peer0.lp.example.com"
}

InstallTokenChainCode() {
# install the chaincode on the two exchange peers
    ExchangeOrg
    peer chaincode install \
        -n ${TOKEN_CC_NAME} \
        -v ${TOKEN_CC_VERSION} \
        -p github.com/chaincode/token/
    echo "peer0.exchange.example.com install chaincode - TokenManage"

    ExchangePeer1
    peer chaincode install \
        -n ${TOKEN_CC_NAME} \
        -v ${TOKEN_CC_VERSION} \
        -p github.com/chaincode/token/
    echo "peer1.exchange.example.com install chaincode - TokenManage"

# install the chaincode on the two LP peers
    LPOrg
    peer chaincode install \
        -n ${TOKEN_CC_NAME} \
        -v ${TOKEN_CC_VERSION} \
        -p github.com/chaincode/token/
    echo "peer0.lp.example.com install chaincode - TokenManage"

    LPPeer1
    peer chaincode install \
        -n ${TOKEN_CC_NAME} \
        -v ${TOKEN_CC_VERSION} \
        -p github.com/chaincode/token/
    echo "peer1.lp.example.com install chaincode - TokenManage"
}

InstallLiquidityChainCode() {
# install the chaincode on the two exchange peers
    ExchangeOrg
    peer chaincode install \
        -n ${LIQUIDITY_CC_NAME} \
        -v ${LIQUIDITY_CC_VERSION} \
        -p github.com/chaincode/liquiditypool/
    echo "peer0.exchange.example.com install chaincode - LiquidityPool"

    ExchangePeer1
    peer chaincode install \
        -n ${LIQUIDITY_CC_NAME} \
        -v ${LIQUIDITY_CC_VERSION} \
        -p github.com/chaincode/liquiditypool/
    echo "peer1.exchange.example.com install chaincode - LiquidityPool"

# install the chaincode on the two LP peers
    LPOrg
    peer chaincode install \
        -n ${LIQUIDITY_CC_NAME} \
        -v ${LIQUIDITY_CC_VERSION} \
        -p github.com/chaincode/liquiditypool/
    echo "peer0.lp.example.com install chaincode - LiquidityPool"

    LPPeer1
    peer chaincode install \
        -n ${LIQUIDITY_CC_NAME} \
        -v ${LIQUIDITY_CC_VERSION} \
        -p github.com/chaincode/liquiditypool/
    echo "peer1.lp.example.com install chaincode - LiquidityPool"
}

InstantiateTokenChainCode() {
    ExchangeOrg
    peer chaincode instantiate \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${TOKEN_CC_NAME} \
        -v ${TOKEN_CC_VERSION} \
        -c '{"Args":["InitToken"]}' \
        -P "AND ('ExchangeMSP.peer', 'LPMSP.peer')"
    echo "instantiate TokenManage chaincode"
    sleep 10
}

InstantiateLiquidityChainCode() {
    ExchangeOrg
    peer chaincode instantiate \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${LIQUIDITY_CC_NAME} \
        -v ${LIQUIDITY_CC_VERSION} \
        -c '{"Args":["InitLiquidityPool"]}' \
        -P "AND ('ExchangeMSP.peer', 'LPMSP.peer')"
    echo "instantiate LiquidityPool chaincode"
    sleep 10
}

case $1 in
    installchannel)
        InstallChannel
        ;;
    joinchannel)
        JoinChannel
        ;;
    anchorupdate)
        AnchorUpdate
        ;;
    installtoken)
        InstallTokenChainCode
        ;;
    installliquidity)
        InstallLiquidityChainCode
        ;;
    instantiatetoken)
        InstantiateTokenChainCode
        ;;
    instantiateliquidity)
        InstantiateLiquidityChainCode
        ;;
    all)
        ExchangeOrg
        echo "开始完整的DEX部署流程..."
        InstallChannel
        JoinChannel
        AnchorUpdate
        InstallTokenChainCode
        InstallLiquidityChainCode
        InstantiateTokenChainCode
        InstantiateLiquidityChainCode
        echo "部署完成!"
        ;;
    *)
        echo "用法: ./env.sh <命令>"
        echo "可用命令:"
        echo "  installchannel        - 创建通道"
        echo "  joinchannel           - 加入通道"
        echo "  anchorupdate          - 更新锚节点"
        echo "  installtoken          - 安装TokenManage链码"
        echo "  installliquidity      - 安装LiquidityPool链码"
        echo "  instantiatetoken      - 实例化TokenManage链码"
        echo "  instantiateliquidity  - 实例化LiquidityPool链码"
        echo "  all                   - 执行完整部署流程"
        ;;
esac
