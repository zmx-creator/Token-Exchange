package com.example.springsdk;

import com.example.springsdk.service.FabricService;
import org.apache.commons.lang3.StringUtils;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.test.context.ActiveProfiles;

import static org.junit.jupiter.api.Assertions.*;

@SpringBootTest
@ActiveProfiles("test")
public class DeFiIntegrationTest {

    @Autowired
    private FabricService fabricService;

    @Test
    public void testCompleteDeFiWorkflow() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 70));
            System.out.println("DeFi 完整集成测试");
            System.out.println(StringUtils.repeat("=", 70));

            System.out.println("\n阶段1: 检查区块链连接");
            String blockchainInfo = fabricService.getBlockchainInfo();
            System.out.println("区块链信息: " + blockchainInfo);

            System.out.println("\n阶段2: 初始化DeFi系统");
            System.out.println("2.1 初始化代币...");
            String tokenInit = fabricService.invokeTokenChaincode("InitToken");
            System.out.println("代币初始化: " + tokenInit);

            System.out.println("2.2 初始化流动性池...");
            String poolInit = fabricService.invokeLiquidityChaincode("InitLiquidityPool");
            System.out.println("流动性池初始化: " + poolInit);

            System.out.println("等待初始化完成...");
            Thread.sleep(5000);

            System.out.println("\n阶段3: 创建测试用户");
            String alice = "alice_" + System.currentTimeMillis();
            String bob = "bob_" + System.currentTimeMillis();

            System.out.println("创建Alice账户...");
            fabricService.invokeTokenChaincode("CreateUserAccount", alice, "alice_pass", "user");

            System.out.println("创建Bob账户...");
            fabricService.invokeTokenChaincode("CreateUserAccount", bob, "bob_pass", "user");

            System.out.println("等待用户创建完成...");
            Thread.sleep(3000);

            System.out.println("\n阶段4: 测试代币功能");
            System.out.println("4.1 查询代币信息...");
            String baseTokenInfo = fabricService.queryTokenChaincode("GetToken", "base token");
            System.out.println("Base Token信息: " + baseTokenInfo);

            System.out.println("4.2 查询总供应量...");
            String totalSupply = fabricService.queryTokenChaincode("GetTotalSupplyByType", "base token");
            System.out.println("Base Token总供应量: " + totalSupply);

            System.out.println("\n阶段5: 测试DEX交易功能");
            System.out.println("5.1 Alice购买代币...");
            String buyResult = fabricService.invokeLiquidityChaincode("BuyToken", alice, "100");
            System.out.println("购买结果: " + buyResult);

            System.out.println("等待购买完成...");
            Thread.sleep(3000);

            System.out.println("5.2 Alice查询余额...");
            String aliceBalance = fabricService.queryTokenChaincode("GetAllUserBalances", alice);
            System.out.println("Alice余额: " + aliceBalance);

            System.out.println("\n阶段6: 测试流动性提供");
            System.out.println("6.1 Bob提供流动性...");
            String stakeResult = fabricService.invokeLiquidityChaincode("Stake", bob, "500", "500");
            System.out.println("质押结果: " + stakeResult);

            System.out.println("等待质押完成...");
            Thread.sleep(3000);

            System.out.println("6.2 查询流动性池状态...");
            String poolAddress = "admin_liquidity_pool_address";
            String poolStatus = fabricService.queryLiquidityChaincode("GetLiquidityPool", poolAddress);
            System.out.println("流动性池状态: " + poolStatus);

            System.out.println("\n阶段7: 测试代币授权功能");
            System.out.println("7.1 Alice授权Bob使用代币...");
            String allowanceResult = fabricService.invokeTokenChaincode("GiveAllowance",
                alice, bob, "50", "base token");
            System.out.println("授权结果: " + allowanceResult);

            System.out.println("等待授权完成...");
            Thread.sleep(3000);

            System.out.println("\n阶段8: 检查链码状态");
            String chaincodeStatus = fabricService.checkChaincodeStatus();
            System.out.println("链码状态: " + chaincodeStatus);

            System.out.println("\n阶段9: 获取通道信息");
            String channelInfo = fabricService.getChannelInfo();
            System.out.println("通道信息: " + channelInfo);

            System.out.println("\n" + StringUtils.repeat("=", 70));
            System.out.println("DeFi 完整集成测试完成!");
            System.out.println(StringUtils.repeat("=", 70) + "\n");

// assertions
            assertNotNull(blockchainInfo);
            assertNotNull(tokenInit);
            assertNotNull(poolInit);
            assertNotNull(baseTokenInfo);
            assertNotNull(totalSupply);
            assertTrue(chaincodeStatus.contains("normal") || chaincodeStatus.contains("正常"));

        } catch (Exception e) {
            System.err.println("DeFi集成测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("DeFi集成测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testConnection() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 50));
            System.out.println("区块链连接测试");
            System.out.println(StringUtils.repeat("=", 50));

            String result = fabricService.queryTokenChaincode("GetTotalSupplyByType", "base token");
            System.out.println("连接测试结果: " + result);
            assertNotNull(result);

            String blockchainInfo = fabricService.getBlockchainInfo();
            System.out.println("区块链信息: " + blockchainInfo);
            assertNotNull(blockchainInfo);
            assertTrue(blockchainInfo.contains("Latest block height"));

            System.out.println("\n区块链连接测试成功!");

        } catch (Exception e) {
            System.err.println("区块链连接测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("区块链连接测试失败: " + e.getMessage());
        }
    }
}
