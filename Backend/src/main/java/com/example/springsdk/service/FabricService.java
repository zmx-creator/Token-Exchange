package com.example.springsdk.service;

import com.example.springsdk.config.FabricConfig;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.hyperledger.fabric.sdk.*;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.Collection;
import java.util.concurrent.CompletableFuture;

@Service
public class FabricService {

    private static final Logger log = LoggerFactory.getLogger(FabricService.class);  // create the logger by hand

    @Autowired
    private Channel channel;

    @Autowired
    private HFClient hfClient;

    // invoke the TokenManage chaincode
    public String invokeTokenChaincode(String function, String... args) throws Exception {
        return invokeChaincode(FabricConfig.getTokenChaincodeName(),
                              FabricConfig.getTokenChaincodeVersion(),
                              function, args);
    }

    // query the TokenManage chaincode
    public String queryTokenChaincode(String function, String... args) throws Exception {
        return queryChaincode(FabricConfig.getTokenChaincodeName(),
                             FabricConfig.getTokenChaincodeVersion(),
                             function, args);
    }

    // invoke the LiquidityPool chaincode
    public String invokeLiquidityChaincode(String function, String... args) throws Exception {
        return invokeChaincode(FabricConfig.getLiquidityChaincodeName(),
                              FabricConfig.getLiquidityChaincodeVersion(),
                              function, args);
    }

    // query the LiquidityPool chaincode
    public String queryLiquidityChaincode(String function, String... args) throws Exception {
        return queryChaincode(FabricConfig.getLiquidityChaincodeName(),
                             FabricConfig.getLiquidityChaincodeVersion(),
                             function, args);
    }

    // generic chaincode invocation
    private String invokeChaincode(String chaincodeName, String chaincodeVersion,
                                   String function, String... args) throws Exception {
        try {
            log.info("Invoking chaincode: {}, function: {}, args: {}",
                     chaincodeName, function, args);

            ChaincodeID chaincodeID = ChaincodeID.newBuilder()
                    .setName(chaincodeName)
                    .setVersion(chaincodeVersion)
                    .build();

            TransactionProposalRequest request = hfClient.newTransactionProposalRequest();
            request.setChaincodeID(chaincodeID);
            request.setFcn(function);
            request.setArgs(args);

            log.info("Sending transaction proposal...");
            Collection<ProposalResponse> responses = channel.sendTransactionProposal(request);

            log.info("Received {} transaction proposal responses", responses.size());

            for (ProposalResponse response : responses) {
                log.info("Response status: {}, message: {}", response.getStatus(), response.getMessage());
                if (response.getStatus() != ChaincodeResponse.Status.SUCCESS) {
                    String errorMsg = "Transaction proposal failed: " + response.getMessage();
                    log.error(errorMsg);
                    throw new RuntimeException(errorMsg);
                }
            }

            log.info("All responses successful, sending transaction to orderer...");
            CompletableFuture<BlockEvent.TransactionEvent> future = channel.sendTransaction(responses);
            BlockEvent.TransactionEvent event = future.get();

            log.info("Transaction submitted successfully, ID: {}", event.getTransactionID());
            return "Transaction successfully submitted, ID: " + event.getTransactionID();

        } catch (Exception e) {
            log.error("Chaincode invocation failed: {}", e.getMessage(), e);
            throw e;
        }
    }

    // generic chaincode query
    private String queryChaincode(String chaincodeName, String chaincodeVersion,
                                  String function, String... args) throws Exception {
        try {
            log.info("Querying chaincode: {}, function: {}, args: {}",
                     chaincodeName, function, args);

            ChaincodeID chaincodeID = ChaincodeID.newBuilder()
                    .setName(chaincodeName)
                    .setVersion(chaincodeVersion)
                    .build();

            QueryByChaincodeRequest request = hfClient.newQueryProposalRequest();
            request.setChaincodeID(chaincodeID);
            request.setFcn(function);
            request.setArgs(args);

            log.info("Sending query request...");
            Collection<ProposalResponse> responses = channel.queryByChaincode(request);

            log.info("Received {} query responses", responses.size());

            for (ProposalResponse response : responses) {
                log.info("Query response status: {}, message: {}", response.getStatus(), response.getMessage());
                if (response.getStatus() == ChaincodeResponse.Status.SUCCESS) {
                    String result = new String(response.getChaincodeActionResponsePayload());
                    log.info("Query successful, result: {}", result);
                    return result;
                } else {
                    String errorMsg = "Query failed: " + response.getMessage();
                    log.error(errorMsg);
                    throw new RuntimeException(errorMsg);
                }
            }

            log.warn("No valid query response received");
            return null;

        } catch (Exception e) {
            log.error("Chaincode query failed: {}", e.getMessage(), e);
            throw e;
        }
    }

    // blockchain information
    public String getBlockchainInfo() throws Exception {
        BlockInfo blockInfo = channel.queryBlockByNumber(channel.queryBlockchainInfo().getHeight() - 1);
        return "Latest block height: " + blockInfo.getBlockNumber() +
               ", Block hash: " + blockInfo.getPreviousHash();
    }

    // channel information
    public String getChannelInfo() throws Exception {
        try {
            BlockchainInfo blockchainInfo = channel.queryBlockchainInfo();
            return String.format("Channel name: %s, Block height: %d, Current block hash: %s",
                channel.getName(),
                blockchainInfo.getHeight(),
                blockchainInfo.getCurrentBlockHash());
        } catch (Exception e) {
            log.error("Failed to get channel info: {}", e.getMessage(), e);
            throw e;
        }
    }

    // check the chaincode status
    public String checkChaincodeStatus() throws Exception {
        try {
            log.info("Checking chaincode status...");

            ChaincodeID tokenChaincodeID = ChaincodeID.newBuilder()
                    .setName(FabricConfig.getTokenChaincodeName())
                    .setVersion(FabricConfig.getTokenChaincodeVersion())
                    .build();

            QueryByChaincodeRequest request = hfClient.newQueryProposalRequest();
            request.setChaincodeID(tokenChaincodeID);
            request.setFcn("GetTotalSupplyByType");
            request.setArgs("base token");

            Collection<ProposalResponse> responses = channel.queryByChaincode(request);

            for (ProposalResponse response : responses) {
                log.info("Chaincode status check response: {}", response.getMessage());
                if (response.getStatus() == ChaincodeResponse.Status.SUCCESS) {
                    return "Chaincode status is normal, can be called normally";
                } else {
                    return "Chaincode status is abnormal: " + response.getMessage();
                }
            }

            return "Cannot get chaincode status information";

        } catch (Exception e) {
            log.error("Chaincode status check failed: {}", e.getMessage(), e);
            return "Chaincode status check failed: " + e.getMessage();
        }
    }

    public Channel getChannel() {
        return this.channel;
    }

    // node log information
    public java.util.Map<String, Object> getNodeLogs(String nodeName) throws Exception {
        java.util.Map<String, Object> nodeLogs = new java.util.HashMap<>();

        try {
            log.info("获取节点日志: {}", nodeName);

            // node configuration of the token project
            java.util.Map<String, String> nodeConfigs = new java.util.HashMap<>();
            // peers
            nodeConfigs.put("peer0.exchange.example.com", "grpc://localhost:7051");
            nodeConfigs.put("peer1.exchange.example.com", "grpc://localhost:7053");
            nodeConfigs.put("peer0.lp.example.com", "grpc://localhost:7055");
            nodeConfigs.put("peer1.lp.example.com", "grpc://localhost:7057");
            // orderers
            nodeConfigs.put("orderer0.example.com", "grpc://localhost:6050");
            nodeConfigs.put("orderer1.example.com", "grpc://localhost:6051");
            nodeConfigs.put("orderer2.example.com", "grpc://localhost:6052");
            nodeConfigs.put("orderer3.example.com", "grpc://localhost:6053");
            nodeConfigs.put("orderer4.example.com", "grpc://localhost:6054");
            nodeConfigs.put("orderer5.example.com", "grpc://localhost:6055");

            if (!nodeConfigs.containsKey(nodeName)) {
                throw new RuntimeException("节点未找到: " + nodeName);
            }

            String nodeUrl = nodeConfigs.get(nodeName);
            boolean isPeer = nodeName.startsWith("peer");
            boolean isOrderer = nodeName.startsWith("orderer");

            nodeLogs.put("nodeName", nodeName);
            nodeLogs.put("nodeType", isPeer ? "Peer" : (isOrderer ? "Orderer" : "Unknown"));
            nodeLogs.put("nodeUrl", nodeUrl);

            java.util.Map<String, Object> statusInfo = new java.util.HashMap<>();

            try {
                ProcessBuilder pb = new ProcessBuilder("docker", "ps", "--filter", "name=" + nodeName, "--format", "{{.Status}}");
                Process process = pb.start();
                java.io.BufferedReader reader = new java.io.BufferedReader(new java.io.InputStreamReader(process.getInputStream()));
                String status = reader.readLine();
                process.waitFor();

                if (status != null && !status.trim().isEmpty()) {
                    statusInfo.put("status", "Online");
                    statusInfo.put("connection", "Running");
                    statusInfo.put("lastSeen", java.time.LocalDateTime.now().toString());
                    statusInfo.put("containerStatus", status.trim());
                } else {
                    statusInfo.put("status", "Offline");
                    statusInfo.put("connection", "Container not running");
                    statusInfo.put("lastSeen", "Unknown");
                }

            } catch (Exception e) {
                log.warn("检查 Docker 容器状态失败: {}", e.getMessage());
                statusInfo.put("status", "Unknown");
                statusInfo.put("connection", "Unknown");
                statusInfo.put("lastSeen", "Unknown");
            }

            java.util.List<String> rawLogs = new java.util.ArrayList<>();

            try {
                // container name mapping for this project
                java.util.Map<String, String> containerNameMap = new java.util.HashMap<>();
                containerNameMap.put("peer0.exchange.example.com", "peer0.exchange.example.com");
                containerNameMap.put("peer1.exchange.example.com", "peer1.exchange.example.com");
                containerNameMap.put("peer0.lp.example.com", "peer0.lp.example.com");
                containerNameMap.put("peer1.lp.example.com", "peer1.lp.example.com");
                containerNameMap.put("orderer0.example.com", "orderer0.example.com");
                containerNameMap.put("orderer1.example.com", "orderer1.example.com");
                containerNameMap.put("orderer2.example.com", "orderer2.example.com");
                containerNameMap.put("orderer3.example.com", "orderer3.example.com");
                containerNameMap.put("orderer4.example.com", "orderer4.example.com");
                containerNameMap.put("orderer5.example.com", "orderer5.example.com");

                String containerName = containerNameMap.get(nodeName);
                log.info("查找容器: {}, 映射到: {}", nodeName, containerName);

                if (containerName == null) {
                    rawLogs.add("错误: 未找到节点 " + nodeName + " 的容器映射");
                    rawLogs.add("支持的节点: " + String.join(", ", containerNameMap.keySet()));
                } else {
                    ProcessBuilder checkPb = new ProcessBuilder("docker", "ps", "-a", "--format", "{{.Names}}");
                    Process checkProcess = checkPb.start();
                    java.io.BufferedReader checkReader = new java.io.BufferedReader(new java.io.InputStreamReader(checkProcess.getInputStream()));
                    String actualContainerName = null;
                    String line;
                    while ((line = checkReader.readLine()) != null) {
                        String container = line.trim();
                        if (container.equals(containerName) || container.contains(nodeName)) {
                            actualContainerName = container;
                            break;
                        }
                    }
                    checkProcess.waitFor();

                    if (actualContainerName == null) {
                        rawLogs.add("错误: 容器 " + containerName + " 不存在");
                        rawLogs.add("请检查 Docker 容器是否正在运行");
                        rawLogs.add("当前可用的容器:");

                        ProcessBuilder listPb = new ProcessBuilder("docker", "ps", "-a", "--format", "{{.Names}}");
                        Process listProcess = listPb.start();
                        java.io.BufferedReader listReader = new java.io.BufferedReader(new java.io.InputStreamReader(listProcess.getInputStream()));
                        String listLine;
                        while ((listLine = listReader.readLine()) != null) {
                            String container = listLine.trim();
                            if (container.contains("peer") || container.contains("orderer")) {
                                rawLogs.add("  - " + container);
                            }
                        }
                        listProcess.waitFor();
                    } else {
                        containerName = actualContainerName;
                        log.info("确认容器存在: {}", containerName);
                    }
                }

                if (containerName == null || containerName.trim().isEmpty()) {
                    rawLogs.add("错误: 未找到节点 " + nodeName + " 的容器");
                    rawLogs.add("提示: 请检查容器名称是否正确");
                } else {
                    log.info("开始读取容器日志: {}", containerName);
                    ProcessBuilder pb = new ProcessBuilder("docker", "logs", containerName, "--tail", "100");
                    Process process = pb.start();

                    java.io.BufferedReader reader = new java.io.BufferedReader(new java.io.InputStreamReader(process.getInputStream()));
                    String logLine;
                    while ((logLine = reader.readLine()) != null) {
                        rawLogs.add(logLine);
                    }

                    java.io.BufferedReader errorReader = new java.io.BufferedReader(new java.io.InputStreamReader(process.getErrorStream()));
                    String errorLine;
                    while ((errorLine = errorReader.readLine()) != null) {
                        rawLogs.add(errorLine);
                    }

                    int exitCode = process.waitFor();
                    log.info("Docker 日志命令退出代码: {}", exitCode);

                    if (rawLogs.isEmpty()) {
                        rawLogs.add("容器 " + containerName + " 还没有日志输出");
                        rawLogs.add("可能的原因: 容器刚刚启动或日志级别设置过高");
                    }
                }

            } catch (Exception e) {
                log.warn("读取 Docker 日志失败: {}", e.getMessage(), e);
                rawLogs.add("错误: 读取 Docker 日志失败 - " + e.getMessage());
                rawLogs.add("请确保 Docker 服务正在运行，并且当前用户有执行 docker 命令的权限");
            }

            nodeLogs.put("statusInfo", statusInfo);
            nodeLogs.put("logs", rawLogs);
            nodeLogs.put("logCount", rawLogs.size());
            nodeLogs.put("logSource", "Docker Container");

            log.info("成功获取节点 {} 的 Docker 日志，共 {} 行", nodeName, rawLogs.size());

        } catch (Exception e) {
            log.error("获取节点日志失败: {}", e.getMessage(), e);
            nodeLogs.put("error", "获取节点日志失败: " + e.getMessage());
        }

        return nodeLogs;
    }
}
