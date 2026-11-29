#!/bin/sh
K=5

PEERROOT=/opt/gopath/src/github.com/hyperledger/fabric/peer/crypto/peerOrganizations
ORDEROOT=/opt/gopath/src/github.com/hyperledger/fabric/peer/crypto/ordererOrganizations

ORDERER0NODE=orderer0.example.com:6050
ORDERER1NODE=orderer1.example.com:6051
ORDERER2NODE=orderer2.example.com:6052
ORDERER3NODE=orderer3.example.com:6053
ORDERER4NODE=orderer4.example.com:6054
ORDERER5NODE=orderer5.example.com:6055

ORDERERNODE=${ORDERER1NODE}

# exchange organisation peers
EXCHANGEPEER0=peer0.exchange.example.com:7051
EXCHANGEPEER1=peer1.exchange.example.com:7053

# LP organisation peers
LPPEER0=peer0.lp.example.com:7055
LPPEER1=peer1.lp.example.com:7057

CHANNEL_NAME=mychannel

# chaincode name and version
DEX_CC_NAME="DEXManage"
DEX_CC_VERSION="1.0"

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

InstallDEXChainCode() {
# install the chaincode on the two exchange peers
    ExchangeOrg
    peer chaincode install \
        -n ${DEX_CC_NAME} \
        -v ${DEX_CC_VERSION} \
        -p github.com/chaincode/dex/
    echo "peer0.exchange.example.com install chaincode - DEXManage"

    ExchangePeer1
    peer chaincode install \
        -n ${DEX_CC_NAME} \
        -v ${DEX_CC_VERSION} \
        -p github.com/chaincode/dex/
    echo "peer1.exchange.example.com install chaincode - DEXManage"

# install the chaincode on the two LP peers
    LPOrg
    peer chaincode install \
        -n ${DEX_CC_NAME} \
        -v ${DEX_CC_VERSION} \
        -p github.com/chaincode/dex/
    echo "peer0.lp.example.com install chaincode - DEXManage"

    LPPeer1
    peer chaincode install \
        -n ${DEX_CC_NAME} \
        -v ${DEX_CC_VERSION} \
        -p github.com/chaincode/dex/
    echo "peer1.lp.example.com install chaincode - DEXManage"
}

InstantiateDEXChainCode() {
    ExchangeOrg
    peer chaincode instantiate \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -v ${DEX_CC_VERSION} \
        -c '{"Args":["InitToken"]}' \
        -c '{"Args":["InitLiquidityPool"]}' \
        -P "OR ('ExchangeMSP.peer', 'LPMSP.peer')"
    echo "instantiate DEXManage chaincode"
    sleep 10
}

TestCreateUserAccounts() {
    echo "========== 创建用户账户测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["InitToken"]}'
    echo "创建代币"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["InitLiquidityPool"]}'
    echo "创建流动池"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["CreateUserAccount", "Admin", "admin123", "admin"]}'
    echo "创建Admin账户"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["CreateUserAccount", "User1", "user1123", "user"]}'
    echo "创建User1账户"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["CreateUserAccount", "User2", "user2123", "user"]}'
    echo "创建User2账户"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["CreateUserAccount", "User3", "user3123", "user"]}'
    echo "创建User3账户"
    sleep 2
}

TestTransfer() {
    echo "========== 转账功能测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["UpdateUserAccount", "User1", "TokenA", "1000", "TokenB", "2000", "lp token", "0"]}'
    echo "给User1充值代币"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["Transfer", "User1", "User2", "100", "TokenA"]}'
    echo "User1转账100 base token给User2"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User1", "TokenA"]}'
    echo "查询User1余额"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "TokenA"]}'
    echo "查询User2余额"
}

TestAllowance() {
    echo "========== 授权功能测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GiveAllowance", "User1", "User2", "50", "TokenA"]}'
    echo "User1授权User2使用50 TokenA"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["TransferFrom", "User2", "User1", "User3", "30", "TokenA"]}'
    echo "User2使用授权转账30 TokenA给User3"
    sleep 2
}

TestGetAllBalances() {
    echo "========== 查询所有余额测试 =========="
    ExchangeOrg

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetAllUserBalances", "User1"]}'
    echo "查询User1所有代币余额"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetAllUserBalances", "User2"]}'
    echo "查询User2所有代币余额"
}

TestForceDeleteAccount() {
    echo "========== 强制删除账户测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["CreateUserAccount", "TestDeleteUser", "test123", "user"]}'
    echo "创建测试账户TestDeleteUser"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["UpdateUserAccount", "TestDeleteUser", "TokenA", "500", "TokenB", "300", "lp token", "0"]}'
    echo "给测试账户充值"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetAllUserBalances", "TestDeleteUser"]}'
    echo "查询测试账户余额"

    # peer chaincode invoke \
    #     -o ${ORDERERNODE} \
    #     -C ${CHANNEL_NAME} \
    #     -n ${TOKEN_CC_NAME} \
    #     -c '{"Args":["ForceDeleteUserAccount", "TestDeleteUser"]}'
    # sleep 2
}

TestGetToken() {
    echo "========== 查询代币信息测试 =========="
    ExchangeOrg

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetToken", "TokenA"]}'
    echo "查询TokenA信息"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetToken", "TokenB"]}'
    echo "查询TokenB信息"
}

TestGetLiquidityPool() {
    echo "========== 获取流动池信息测试 =========="
    ExchangeOrg

# read the pool state
    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetLiquidityPool", "1"]}'
    echo "获取流动池信息"
}

TestBuyToken() {
    echo "========== 买入代币测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["UpdateUserAccount", "User1", "TokenA", "100", "TokenB", "5000", "lp token", "0"]}'
    echo "给User1充值TokenB"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["BuyTokenA", "User1", "100"]}'
    echo "User1买入100 TokenA"
    sleep 10

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["BuyTokenA", "User1", "100"]}'
    echo "User1买入100 TokenA"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User1", "TokenA"]}'
    echo "查询User1购买后的TokenA余额"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User1", "TokenB"]}'
    echo "查询User1购买后的TokenB余额"

# read the pool state
    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetLiquidityPool", "Admin"]}'
    echo "获取流动池信息"

# read the pool state
    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetLiquidityPool", "Admin"]}'
    echo "获取流动池信息"
}

TestSellToken() {
    echo "========== 卖出代币测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["BuyTokenB", "User1", "50"]}'
    echo "User1卖出50 TokenA"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User1", "TokenA"]}'
    echo "查询User1卖出后的50 TokenA余额"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["SearchTransactions", "User1", "swap"]}'
    echo "查询User1卖出后的50 Tokenb余额"
}

TestStake() {
    echo "========== 提供流动性测试 =========="
    ExchangeOrg

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["UpdateUserAccount", "User2", "TokenA", "1000", "TokenB", "1000", "lp token", "0"]}'
    echo "给User2充值用于提供流动性"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "TokenA"]}'
    echo "查询User2的base token余额"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "TokenB"]}'
    echo "查询User2的price token余额"
    sleep 2

    peer chaincode invoke \
        -o ${ORDERERNODE} \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["Stake", "User2", "100"]}'
    echo "User2提供流动性"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "lp token"]}'
    echo "查询User2获得的LP代币数量"

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "TokenA"]}'
    echo "查询User2的base token余额"
    sleep 2

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "TokenB"]}'
    echo "查询User2的price token余额"
    sleep 2
}

TestUnstake() {
    echo "========== 移除流动性测试 =========="
    ExchangeOrg

    peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "lp token"]}'
    echo "查询User2的LP代币余额（移除前）"

    LP_BALANCE=$(peer chaincode query \
        -C ${CHANNEL_NAME} \
        -n ${DEX_CC_NAME} \
        -c '{"Args":["GetUserBalance", "User2", "lp token"]}' | jq -r '.balance')

    if [ "$LP_BALANCE" != "null" ] && [ "$LP_BALANCE" != "0" ]; then
        REMOVE_AMOUNT=$(echo "$LP_BALANCE / 2" | bc)
        echo "User2移除$REMOVE_AMOUNT LP代币"

        peer chaincode invoke \
            -o ${ORDERERNODE} \
            -C ${CHANNEL_NAME} \
            -n ${DEX_CC_NAME} \
            -c "{\"Args\":[\"Unstake\", \"User2\",  \"50\"]}"
        echo "User2移除50%的流动性"
        sleep 2

        peer chaincode query \
            -C ${CHANNEL_NAME} \
            -n ${DEX_CC_NAME} \
            -c '{"Args":["GetUserBalance", "User2", "lp token"]}'
        echo "查询User2移除流动性后的LP代币余额"
    else
        echo "User2没有LP代币，跳过移除流动性测试"
    fi
}

TestTokenManageChainCode() {
    echo "========== 开始测试TokenManage链码 =========="
    TestCreateUserAccounts
    TestTransfer
    TestAllowance
    TestGetAllBalances
    TestGetToken
    echo "========== TokenManage链码测试完成 =========="
}

TestLiquidityPoolChainCode() {
    echo "========== 开始测试LiquidityPool链码 =========="
    TestGetLiquidityPool
    TestBuyToken
    TestSellToken
    TestStake
    TestUnstake
    echo "========== LiquidityPool链码测试完成 =========="
}

TestAll() {
    echo "开始完整的DEX测试流程..."

    InstallChannel
    JoinChannel
    # AnchorUpdate skipped: config blocks are not byte-identical across orderers

    InstallTokenChainCode
    InstallLiquidityChainCode
    InstantiateTokenChainCode
    InstantiateLiquidityChainCode

    ExchangeOrg
    TestTokenManageChainCode

    TestLiquidityPoolChainCode

    echo "========== 所有测试完成 =========="
}

case $1 in
    installchannel)
        InstallChannel
        ;;
    joinchannel)
        JoinChannel
        ;;
    anchorupdate)
    # AnchorUpdate skipped: config blocks are not byte-identical across orderers
        ;;
    testtoken)
        TestTokenManageChainCode
        ;;
    testliquidity)
        TestLiquidityPoolChainCode
        ;;
    testall)
        TestAll
        ;;
    all)
        ExchangeOrg
        echo "开始完整的DEX部署流程..."
        InstallChannel
        JoinChannel
    # AnchorUpdate skipped: config blocks are not byte-identical across orderers
        InstallDEXChainCode
        InstantiateDEXChainCode

        echo "部署完成!"
        ;;
    *)
        echo "用法: ./env.sh <命令>"
        echo "可用命令:"
        echo "  部署命令:"
        echo "    installchannel        - 创建通道"
        echo "    joinchannel           - 加入通道"
        echo "    anchorupdate          - 更新锚节点"
        echo "    installtoken          - 安装TokenManage链码"
        echo "    installliquidity      - 安装LiquidityPool链码"
        echo "    instantiatetoken      - 实例化TokenManage链码"
        echo "    instantiateliquidity  - 实例化LiquidityPool链码"
        echo "    all                   - 执行完整部署流程"
        echo "  测试命令:"
        echo "    testtoken             - 测试TokenManage链码"
        echo "    testliquidity         - 测试LiquidityPool链码"
        echo "    testall               - 执行完整测试流程"
        ;;
esac
