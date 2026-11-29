#!/bin/bash

export FABRIC_CFG_PATH=${PWD}
export PATH=${PWD}/bin:${PATH}

# organization configuration
ORG_EXCHANGE=exchange.example.com
ORG_LP=lp.example.com
ORDERER_DOMAIN=example.com
CHANNEL_NAME=mychannel

CPAllFiles() {
    echo "复制keystore文件..."

    for user in Admin; do
        PREFIX="crypto-config/peerOrganizations/${ORG_EXCHANGE}/users/${user}@${ORG_EXCHANGE}/msp/keystore"
        if [ -d "${PREFIX}" ]; then
            files=($(ls ${PREFIX}))
            if [ ${#files[@]} -gt 0 ]; then
                cd ${PREFIX}
                cp ${files[0]} ./key.pem
                cd -
                echo "已复制 ${ORG_EXCHANGE} 的 ${user} keystore"
            fi
        fi
    done

    for user in Admin; do
        PREFIX="crypto-config/peerOrganizations/${ORG_LP}/users/${user}@${ORG_LP}/msp/keystore"
        if [ -d "${PREFIX}" ]; then
            files=($(ls ${PREFIX}))
            if [ ${#files[@]} -gt 0 ]; then
                cd ${PREFIX}
                cp ${files[0]} ./key.pem
                cd -
                echo "已复制 ${ORG_LP} 的 ${user} keystore"
            fi
        fi
    done
}

Clean() {
    rm -rf ./channel-artifacts
    rm -rf ./crypto-config
    rm -rf ./production
    rm -rf /tmp/crypto
}

case $1 in
    cli)
        env IMAGETAG=${VERSION} docker-compose -f ./docker-compose-cli.yaml up -d
        docker exec -ti cli /bin/bash
        ;;
    up)
        CPAllFiles
        env IMAGETAG=${VERSION} docker-compose -f ./docker-compose-cli.yaml up -d
        sleep 3
        docker exec cli /bin/bash -c "scripts/env.sh all"
        ;;
    down)
        docker kill $(docker ps -qa)
        echo y | docker system prune
        docker rmi $(docker images | grep 'dev-*' | awk '{print $3}')
        echo y | docker system prune
        Clean
        ;;
esac
