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
public class LiquidityPoolChaincodeTest {

    @Autowired
    private FabricService fabricService;

    @Test
    public void testInitLiquidityPool() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试流动性池初始化");
            System.out.println(StringUtils.repeat("=", 60));

            String result = fabricService.invokeLiquidityChaincode("InitLiquidityPool");
            System.out.println("流动性池初始化结果: " + result);
            assertNotNull(result);
            assertTrue(result.contains("Transaction successfully submitted"));

        } catch (Exception e) {
            System.err.println("流动性池初始化测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("流动性池初始化测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testGetLiquidityPool() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试获取流动性池信息");
            System.out.println(StringUtils.repeat("=", 60));

            fabricService.invokeLiquidityChaincode("InitLiquidityPool");

            System.out.println("等待交易确认...");
            Thread.sleep(3000);

            String poolAddress = "admin_liquidity_pool_address";
            String result = fabricService.queryLiquidityChaincode("GetLiquidityPool", poolAddress);
            System.out.println("流动性池信息: " + result);
            assertNotNull(result);

        } catch (Exception e) {
            System.err.println("获取流动性池信息测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("获取流动性池信息测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testTradingWorkflow() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试交易工作流");
            System.out.println(StringUtils.repeat("=", 60));

            System.out.println("\n步骤1: 初始化代币");
            fabricService.invokeTokenChaincode("InitToken");

            System.out.println("\n步骤2: 初始化流动性池");
            fabricService.invokeLiquidityChaincode("InitLiquidityPool");

            System.out.println("等待初始化完成...");
            Thread.sleep(3000);

            System.out.println("\n步骤3: 创建测试用户");
            String testUser = "trader_" + System.currentTimeMillis();
            fabricService.invokeTokenChaincode("CreateUserAccount", testUser, "password", "user");

            System.out.println("等待用户创建...");
            Thread.sleep(3000);

            System.out.println("\n步骤4: 测试购买代币");
            String buyResult = fabricService.invokeLiquidityChaincode("BuyToken",
                testUser, "100");
            System.out.println("购买代币结果: " + buyResult);

            System.out.println("等待交易确认...");
            Thread.sleep(3000);

            System.out.println("\n步骤5: 测试卖出代币");
            String sellResult = fabricService.invokeLiquidityChaincode("SellToken",
                testUser, "50");
            System.out.println("卖出代币结果: " + sellResult);

            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("交易工作流测试完成!");
            System.out.println(StringUtils.repeat("=", 60) + "\n");

        } catch (Exception e) {
            System.err.println("交易工作流测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("交易工作流测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testLiquidityProvisionWorkflow() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试流动性提供工作流");
            System.out.println(StringUtils.repeat("=", 60));

            System.out.println("\n步骤1: 初始化代币和流动性池");
            fabricService.invokeTokenChaincode("InitToken");
            fabricService.invokeLiquidityChaincode("InitLiquidityPool");

            System.out.println("等待初始化完成...");
            Thread.sleep(3000);

            System.out.println("\n步骤2: 创建流动性提供者");
            String lpUser = "liquidity_provider_" + System.currentTimeMillis();
            fabricService.invokeTokenChaincode("CreateUserAccount", lpUser, "password", "user");

            System.out.println("等待用户创建...");
            Thread.sleep(3000);

            System.out.println("\n步骤3: 提供流动性");
            String stakeResult = fabricService.invokeLiquidityChaincode("Stake",
                lpUser, "1000", "1000");
            System.out.println("提供流动性结果: " + stakeResult);

            System.out.println("等待交易确认...");
            Thread.sleep(3000);

            System.out.println("\n步骤4: 移除流动性");
            String unstakeResult = fabricService.invokeLiquidityChaincode("Unstake",
                lpUser, "percentage", "50");
            System.out.println("移除流动性结果: " + unstakeResult);

            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("流动性提供工作流测试完成!");
            System.out.println(StringUtils.repeat("=", 60) + "\n");

        } catch (Exception e) {
            System.err.println("流动性提供工作流测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("流动性提供工作流测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testTransactionHistory() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试交易历史查询");
            System.out.println(StringUtils.repeat("=", 60));

            fabricService.invokeTokenChaincode("InitToken");
            fabricService.invokeLiquidityChaincode("InitLiquidityPool");

            String testUser = "history_user_" + System.currentTimeMillis();
            fabricService.invokeTokenChaincode("CreateUserAccount", testUser, "password", "user");

            System.out.println("等待设置完成...");
            Thread.sleep(3000);

            System.out.println("\n查询swap交易历史");
            String swapHistory = fabricService.queryLiquidityChaincode("SearchTransactions",
                testUser, "swap");
            System.out.println("Swap交易历史: " + swapHistory);

            System.out.println("\n查询lp交易历史");
            String lpHistory = fabricService.queryLiquidityChaincode("SearchTransactions",
                testUser, "lp");
            System.out.println("LP交易历史: " + lpHistory);

            System.out.println("\n查询转账历史");
            String transferHistory = fabricService.queryTokenChaincode("SearchTransferRecord",
                testUser, "transfer");
            System.out.println("转账历史: " + transferHistory);

            assertNotNull(swapHistory);
            assertNotNull(lpHistory);
            assertNotNull(transferHistory);

        } catch (Exception e) {
            System.err.println("交易历史查询测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("交易历史查询测试失败: " + e.getMessage());
        }
    }
}
