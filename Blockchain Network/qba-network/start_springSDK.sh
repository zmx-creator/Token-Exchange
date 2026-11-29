#!/bin/bash

rm -rf ./springSDK/src/main/resources/crypto-config
cp -r crypto-config ./springSDK/src/main/resources/

# Change to the specified directory
cd ./springSDK

# Clean and compile
echo "Compiling the Spring Boot project"
mvn clean compile

# Start the network
echo "Starting the network"
mvn spring-boot:run
