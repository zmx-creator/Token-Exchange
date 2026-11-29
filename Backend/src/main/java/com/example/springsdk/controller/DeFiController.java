package com.example.springsdk.controller;

import com.example.springsdk.service.FabricService;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.HashMap;
import java.util.Map;

@RestController
@RequestMapping("/api/defi")
@CrossOrigin(origins = "*")
public class DeFiController {

    private static final Logger log = LoggerFactory.getLogger(DeFiController.class);

    @Autowired
    private FabricService fabricService;

// blockchain information
    @GetMapping("/info")
    public ResponseEntity<Map<String, Object>> getBlockchainInfo() {
        Map<String, Object> response = new HashMap<>();
        try {
            String info = fabricService.getBlockchainInfo();
            response.put("success", true);
            response.put("data", info);
            response.put("message", "获取区块链信息成功");
        } catch (Exception e) {
            log.error("获取区块链信息失败", e);
            response.put("success", false);
            response.put("message", "获取区块链信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }
// initialise the liquidity pool
    @PostMapping("/liquidity-pool/init")
    public ResponseEntity<Map<String, Object>> initLiquidityPool() {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.invokeLiquidityChaincode("InitLiquidityPool");
            response.put("success", true);
            response.put("data", result);
            response.put("message", "初始化流动性池成功");
        } catch (Exception e) {
            log.error("初始化流动性池失败", e);
            response.put("success", false);
            response.put("message", "初始化流动性池失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// initialise tokens
    @PostMapping("/token/init")
    public ResponseEntity<Map<String, Object>> initTokens() {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.invokeTokenChaincode("InitToken");
            response.put("success", true);
            response.put("data", result);
            response.put("message", "初始化代币成功");
        } catch (Exception e) {
            log.error("初始化代币失败", e);
            response.put("success", false);
            response.put("message", "初始化代币失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// liquidity pool information
    @GetMapping("/liquidity-pool/{address}")
    public ResponseEntity<Map<String, Object>> getLiquidityPool(@PathVariable String address) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryLiquidityChaincode("GetLiquidityPool", address);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取流动性池信息成功");
        } catch (Exception e) {
            log.error("获取流动性池信息失败", e);
            response.put("success", false);
            response.put("message", "获取流动性池信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// buy token A
    @PostMapping("/trade/buyA")
    public ResponseEntity<Map<String, Object>> buyTokenA(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String user = requestBody.get("user");
            String TokenAAmount = requestBody.get("TokenAAmount");

            if (user == null || TokenAAmount == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: user 或 TokenAAmount");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeLiquidityChaincode("BuyTokenA", user, TokenAAmount);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "购买代币成功");
        } catch (Exception e) {
            log.error("购买代币失败", e);
            response.put("success", false);
            response.put("message", "购买代币失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// buy token B
    @PostMapping("/trade/buyB")
    public ResponseEntity<Map<String, Object>> buyTokenB(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String user = requestBody.get("user");
            String TokenBAmount = requestBody.get("TokenBAmount");

            if (user == null || TokenBAmount == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: user 或 TokenBAmount");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeLiquidityChaincode("BuyTokenB", user, TokenBAmount);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "购买代币成功");
        } catch (Exception e) {
            log.error("购买代币失败", e);
            response.put("success", false);
            response.put("message", "购买代币失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// provide liquidity, that is stake
    @PostMapping("/liquidity/stake")
    public ResponseEntity<Map<String, Object>> stake(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String user = requestBody.get("user");
            String TokenAAmount = requestBody.get("TokenAAmount");

            if (user == null || TokenAAmount == null ) {
                response.put("success", false);
                response.put("message", "缺少必要参数: user, TokenAAmount");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeLiquidityChaincode("Stake", user, TokenAAmount);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "提供流动性成功");
        } catch (Exception e) {
            log.error("提供流动性失败", e);
            response.put("success", false);
            response.put("message", "提供流动性失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// remove liquidity, that is unstake
    @PostMapping("/liquidity/unstake")
    public ResponseEntity<Map<String, Object>> unstake(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String user = requestBody.get("user");
            String value = requestBody.get("value");

            if (user == null || value == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: user, value");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeLiquidityChaincode("Unstake", user, value);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "移除流动性成功");
        } catch (Exception e) {
            log.error("移除流动性失败", e);
            response.put("success", false);
            response.put("message", "移除流动性失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// query the transaction history
    @GetMapping("/transactions/{user}/{type}")
    public ResponseEntity<Map<String, Object>> searchTransactions(
            @PathVariable String user,
            @PathVariable String type) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result;
            if ("swap".equals(type) || "lp".equals(type)) {
                result = fabricService.queryLiquidityChaincode("SearchTransactions", user, type);
            } else {
                result = fabricService.queryTokenChaincode("SearchTransferRecord", user, type);
            }
            response.put("success", true);
            response.put("data", result);
            response.put("message", "查询交易历史成功");
        } catch (Exception e) {
            log.error("查询交易历史失败", e);
            response.put("success", false);
            response.put("message", "查询交易历史失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// create a user account
    @PostMapping("/user/create")
    public ResponseEntity<Map<String, Object>> createUserAccount(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String userId = requestBody.get("userId");
            String password = requestBody.get("password");
            String authority = requestBody.get("authority");

            if (userId == null || password == null || authority == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: userId, password 或 authority");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeTokenChaincode("CreateUserAccount", userId, password, authority);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "创建用户账户成功");
        } catch (Exception e) {
            log.error("创建用户账户失败", e);
            response.put("success", false);
            response.put("message", "创建用户账户失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// user account information
    @GetMapping("/user/{userId}")
    public ResponseEntity<Map<String, Object>> getUserAccount(@PathVariable String userId) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetUserAccount", userId);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取用户账户信息成功");
        } catch (Exception e) {
            log.error("获取用户账户信息失败", e);
            response.put("success", false);
            response.put("message", "获取用户账户信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// list every user
    @GetMapping("/users/all")
    public ResponseEntity<Map<String, Object>> getAllUsers() {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("QueryAllUsers");
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取所有用户列表成功");
        } catch (Exception e) {
            log.error("获取所有用户列表失败", e);
            response.put("success", false);
            response.put("message", "获取所有用户列表失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// balance of a user
    @GetMapping("/user/{userId}/balance/{token}")
    public ResponseEntity<Map<String, Object>> getUserBalance(
            @PathVariable String userId,
            @PathVariable String token) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetUserBalance", userId, token);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取用户余额成功");
        } catch (Exception e) {
            log.error("获取用户余额失败", e);
            response.put("success", false);
            response.put("message", "获取用户余额失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// every token balance of a user
    @GetMapping("/user/{userId}/balances")
    public ResponseEntity<Map<String, Object>> getAllUserBalances(@PathVariable String userId) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetAllUserBalances", userId);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取用户所有代币余额成功");
        } catch (Exception e) {
            log.error("获取用户所有代币余额失败", e);
            response.put("success", false);
            response.put("message", "获取用户所有代币余额失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// transfer
    @PostMapping("/transfer")
    public ResponseEntity<Map<String, Object>> transfer(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String from = requestBody.get("from");
            String to = requestBody.get("to");
            String amount = requestBody.get("amount");
            String tokenType = requestBody.get("tokenType");

            if (from == null || to == null || amount == null || tokenType == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: from, to, amount 或 tokenType");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeTokenChaincode("Transfer", from, to, amount, tokenType);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "转账成功");
        } catch (Exception e) {
            log.error("转账失败", e);
            response.put("success", false);
            response.put("message", "转账失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// transfer using an allowance
    @PostMapping("/transfer/from")
    public ResponseEntity<Map<String, Object>> transferFrom(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String spender = requestBody.get("spender");
            String from = requestBody.get("from");
            String to = requestBody.get("to");
            String amount = requestBody.get("amount");
            String tokenType = requestBody.get("tokenType");

            if (spender == null || from == null || to == null || amount == null || tokenType == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: spender, from, to, amount 或 tokenType");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeTokenChaincode("TransferFrom", spender, from, to, amount, tokenType);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "授权转账成功");
        } catch (Exception e) {
            log.error("授权转账失败", e);
            response.put("success", false);
            response.put("message", "授权转账失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// approve an allowance
    @PostMapping("/allowance")
    public ResponseEntity<Map<String, Object>> giveAllowance(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String owner = requestBody.get("owner");
            String spender = requestBody.get("spender");
            String amount = requestBody.get("amount");
            String tokenType = requestBody.get("tokenType");

            if (owner == null || spender == null || amount == null || tokenType == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: owner, spender, amount 或 tokenType");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeTokenChaincode("GiveAllowance", owner, spender, amount, tokenType);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "授权成功");
        } catch (Exception e) {
            log.error("授权失败", e);
            response.put("success", false);
            response.put("message", "授权失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// token information
    @GetMapping("/token/{tokenType}")
    public ResponseEntity<Map<String, Object>> getToken(@PathVariable String tokenType) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetToken", tokenType);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取代币信息成功");
        } catch (Exception e) {
            log.error("获取代币信息失败", e);
            response.put("success", false);
            response.put("message", "获取代币信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// total token supply
    @GetMapping("/token/{tokenType}/total-supply")
    public ResponseEntity<Map<String, Object>> getTotalSupplyByType(@PathVariable String tokenType) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetTotalSupplyByType", tokenType);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "获取代币总供应量成功");
        } catch (Exception e) {
            log.error("获取代币总供应量失败", e);
            response.put("success", false);
            response.put("message", "获取代币总供应量失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// update a user account
    @PostMapping("/user/update")
    public ResponseEntity<Map<String, Object>> updateUserAccount(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String userId = requestBody.get("userId");
            String TokenAType = requestBody.get("TokenAType");
            String TokenACount = requestBody.get("TokenACount");
            String TokenBType = requestBody.get("TokenBType");
            String TokenBCount = requestBody.get("TokenBCount");
            String lpTokenType = requestBody.get("lpTokenType");
            String lpTokenCount = requestBody.get("lpTokenCount");

            if (userId == null || TokenAType == null || TokenACount == null ||
                TokenBType == null || TokenBCount == null ||
                lpTokenType == null || lpTokenCount == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeTokenChaincode("UpdateUserAccount",
                userId, TokenAType, TokenACount, TokenBType,
                TokenBCount, lpTokenType, lpTokenCount);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "更新用户账户成功");
        } catch (Exception e) {
            log.error("更新用户账户失败", e);
            response.put("success", false);
            response.put("message", "更新用户账户失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// delete a user account
    @DeleteMapping("/user/{userId}")
    public ResponseEntity<Map<String, Object>> deleteUserAccount(@PathVariable String userId) {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.invokeTokenChaincode("DeleteUserAccount", userId);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "删除用户账户成功");
        } catch (Exception e) {
            log.error("删除用户账户失败", e);
            response.put("success", false);
            response.put("message", "删除用户账户失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// update the liquidity pool
    @PostMapping("/liquidity-pool/update")
    public ResponseEntity<Map<String, Object>> updateLiquidityPool(@RequestBody Map<String, String> requestBody) {
        Map<String, Object> response = new HashMap<>();
        try {
            String poolAddress = requestBody.get("poolAddress");
            String TokenAAmount = requestBody.get("TokenAAmount");
            String TokenBAmount = requestBody.get("TokenBAmount");

            if (poolAddress == null || TokenAAmount == null || TokenBAmount == null) {
                response.put("success", false);
                response.put("message", "缺少必要参数: poolAddress, TokenAAmount 或 TokenB");
                return ResponseEntity.ok(response);
            }

            String result = fabricService.invokeLiquidityChaincode("UpdateLiquidityPool",
                poolAddress, TokenAAmount, TokenBAmount);
            response.put("success", true);
            response.put("data", result);
            response.put("message", "更新流动性池成功");
        } catch (Exception e) {
            log.error("更新流动性池失败", e);
            response.put("success", false);
            response.put("message", "更新流动性池失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// test the blockchain connection
    @GetMapping("/test/connection")
    public ResponseEntity<Map<String, Object>> testConnection() {
        Map<String, Object> response = new HashMap<>();
        try {
            String result = fabricService.queryTokenChaincode("GetTotalSupplyByType", "TokenA");
            response.put("success", true);
            response.put("data", result);
            response.put("message", "区块链连接测试成功");
        } catch (Exception e) {
            log.error("区块链连接测试失败", e);
            response.put("success", false);
            response.put("message", "区块链连接测试失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

    // @GetMapping("/transactions/all")
    // public ResponseEntity<Map<String, Object>> getAllTransactions() {
    //     Map<String, Object> response = new HashMap<>();
    //     try {
    //         List<Map<String, Object>> txList = fabricService.getAllTransactions();
    //         response.put("success", true);
    //         response.put("data", txList);
    //     } catch (Exception e) {
    //         response.put("success", false);
    //     }
    //     return ResponseEntity.ok(response);
    // }

// peer information
    @GetMapping("/peers")
    public ResponseEntity<Map<String, Object>> getPeers() {
        Map<String, Object> response = new HashMap<>();
        try {
            java.util.List<java.util.Map<String, String>> peers = new java.util.ArrayList<>();
            for (org.hyperledger.fabric.sdk.Peer peer : fabricService.getChannel().getPeers()) {
                java.util.Map<String, String> info = new java.util.HashMap<>();
                info.put("name", peer.getName());
                info.put("url", peer.getUrl());
                peers.add(info);
            }
            response.put("success", true);
            response.put("data", peers);
            response.put("message", "获取 Peer 节点信息成功");
        } catch (Exception e) {
            log.error("获取 Peer 节点信息失败", e);
            response.put("success", false);
            response.put("message", "获取 Peer 节点信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// orderer information
    @GetMapping("/orderers")
    public ResponseEntity<Map<String, Object>> getOrderers() {
        Map<String, Object> response = new HashMap<>();
        try {
            java.util.List<java.util.Map<String, String>> orderers = new java.util.ArrayList<>();
            for (org.hyperledger.fabric.sdk.Orderer orderer : fabricService.getChannel().getOrderers()) {
                java.util.Map<String, String> info = new java.util.HashMap<>();
                info.put("name", orderer.getName());
                info.put("url", orderer.getUrl());
                orderers.add(info);
            }
            response.put("success", true);
            response.put("data", orderers);
            response.put("message", "获取 Orderer 节点信息成功");
        } catch (Exception e) {
            log.error("获取 Orderer 节点信息失败", e);
            response.put("success", false);
            response.put("message", "获取 Orderer 节点信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// node log information
    @GetMapping("/nodes/{nodeName}/logs")
    public ResponseEntity<Map<String, Object>> getNodeLogs(@PathVariable String nodeName) {
        Map<String, Object> response = new HashMap<>();
        try {
            java.util.Map<String, Object> nodeLogs = fabricService.getNodeLogs(nodeName);
            response.put("success", true);
            response.put("data", nodeLogs);
            response.put("message", "获取节点日志信息成功");
        } catch (Exception e) {
            log.error("获取节点日志信息失败", e);
            response.put("success", false);
            response.put("message", "获取节点日志信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// chaincode status
    @GetMapping("/chaincode/status")
    public ResponseEntity<Map<String, Object>> checkChaincodeStatus() {
        Map<String, Object> response = new HashMap<>();
        try {
            String status = fabricService.checkChaincodeStatus();
            response.put("success", true);
            response.put("data", status);
            response.put("message", "链码状态检查完成");
        } catch (Exception e) {
            log.error("链码状态检查失败", e);
            response.put("success", false);
            response.put("message", "链码状态检查失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// channel information
    @GetMapping("/channel/info")
    public ResponseEntity<Map<String, Object>> getChannelInfo() {
        Map<String, Object> response = new HashMap<>();
        try {
            String info = fabricService.getChannelInfo();
            response.put("success", true);
            response.put("data", info);
            response.put("message", "获取通道信息成功");
        } catch (Exception e) {
            log.error("获取通道信息失败", e);
            response.put("success", false);
            response.put("message", "获取通道信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }

// chaincode configuration
    @GetMapping("/chaincode/config")
    public ResponseEntity<Map<String, Object>> getChaincodeConfig() {
        Map<String, Object> response = new HashMap<>();
        try {
            java.util.List<java.util.Map<String, Object>> chaincodes = new java.util.ArrayList<>();

// TokenManage chaincode
            java.util.Map<String, Object> tokenChaincode = new java.util.HashMap<>();
            tokenChaincode.put("name", com.example.springsdk.config.FabricConfig.getTokenChaincodeName());
            tokenChaincode.put("version", com.example.springsdk.config.FabricConfig.getTokenChaincodeVersion());
            tokenChaincode.put("type", "TokenManage");
            try {
                String testResult = fabricService.queryTokenChaincode("GetTotalSupplyByType", "base token");
                tokenChaincode.put("deployed", true);
                tokenChaincode.put("status", "正常");
            } catch (Exception e) {
                tokenChaincode.put("deployed", false);
                tokenChaincode.put("status", "异常: " + e.getMessage());
            }
            chaincodes.add(tokenChaincode);

// LiquidityPool chaincode
            java.util.Map<String, Object> liquidityChaincode = new java.util.HashMap<>();
            liquidityChaincode.put("name", com.example.springsdk.config.FabricConfig.getLiquidityChaincodeName());
            liquidityChaincode.put("version", com.example.springsdk.config.FabricConfig.getLiquidityChaincodeVersion());
            liquidityChaincode.put("type", "LiquidityPool");
            try {
                String testResult = fabricService.queryLiquidityChaincode("GetLiquidityPool", "Admin");
                liquidityChaincode.put("deployed", true);
                liquidityChaincode.put("status", "正常");
            } catch (Exception e) {
                liquidityChaincode.put("deployed", false);
                liquidityChaincode.put("status", "异常: " + e.getMessage());
            }
            chaincodes.add(liquidityChaincode);

// channel information
            java.util.Map<String, Object> channelInfo = new java.util.HashMap<>();
            try {
                String channelInfoStr = fabricService.getChannelInfo();
                channelInfo.put("name", com.example.springsdk.config.FabricConfig.getChannelName());
                channelInfo.put("info", channelInfoStr);
            } catch (Exception e) {
                channelInfo.put("name", com.example.springsdk.config.FabricConfig.getChannelName());
                channelInfo.put("info", "无法获取通道详细信息");
            }
            channelInfo.put("organizations", java.util.Arrays.asList(
                com.example.springsdk.config.FabricConfig.getMSPIdExchange(),
                com.example.springsdk.config.FabricConfig.getMSPIdLP()
            ));

            java.util.Map<String, Object> data = new java.util.HashMap<>();
            data.put("chaincodes", chaincodes);
            data.put("channel", channelInfo);

            response.put("success", true);
            response.put("data", data);
            response.put("message", "获取链码配置信息成功");
        } catch (Exception e) {
            log.error("获取链码配置信息失败", e);
            response.put("success", false);
            response.put("message", "获取链码配置信息失败: " + e.getMessage());
        }
        return ResponseEntity.ok(response);
    }
}
