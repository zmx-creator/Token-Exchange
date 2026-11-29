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
public class TokenManageChaincodeTest {

    @Autowired
    private FabricService fabricService;

    private static final String TEST_USER_ID = "test_user_" + System.currentTimeMillis();

    @Test
    public void testInitToken() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试代币初始化");
            System.out.println(StringUtils.repeat("=", 60));

            String result = fabricService.invokeTokenChaincode("InitToken");
            System.out.println("代币初始化结果: " + result);
            assertNotNull(result);
            assertTrue(result.contains("Transaction successfully submitted"));

        } catch (Exception e) {
            System.err.println("代币初始化测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("代币初始化测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testCreateUserAccount() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试创建用户账户");
            System.out.println(StringUtils.repeat("=", 60));

            String userId = "user_" + System.currentTimeMillis();
            String result = fabricService.invokeTokenChaincode("CreateUserAccount",
                userId, "password123", "user");
            System.out.println("创建用户账户结果: " + result);
            assertNotNull(result);
            assertTrue(result.contains("Transaction successfully submitted"));

        } catch (Exception e) {
            System.err.println("创建用户账户测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("创建用户账户测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testGetTokenInfo() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试获取代币信息");
            System.out.println(StringUtils.repeat("=", 60));

            String result = fabricService.queryTokenChaincode("GetToken", "base token");
            System.out.println("获取代币信息结果: " + result);
            assertNotNull(result);

        } catch (Exception e) {
            System.err.println("获取代币信息测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("获取代币信息测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testGetTotalSupply() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试获取代币总供应量");
            System.out.println(StringUtils.repeat("=", 60));

            String result = fabricService.queryTokenChaincode("GetTotalSupplyByType", "base token");
            System.out.println("获取代币总供应量结果: " + result);
            assertNotNull(result);

        } catch (Exception e) {
            System.err.println("获取代币总供应量测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("获取代币总供应量测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testTransfer() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试转账功能");
            System.out.println(StringUtils.repeat("=", 60));

            String user1 = "sender_" + System.currentTimeMillis();
            String user2 = "receiver_" + System.currentTimeMillis();

// create user 1
            fabricService.invokeTokenChaincode("CreateUserAccount", user1, "pass1", "user");
// create user 2
            fabricService.invokeTokenChaincode("CreateUserAccount", user2, "pass2", "user");

// wait for the transaction to commit
            Thread.sleep(3000);

            // fabricService.invokeTokenChaincode("Mint", user1, "1000", "base token");

// test a transfer
            String result = fabricService.invokeTokenChaincode("Transfer",
                user1, user2, "100", "base token");
            System.out.println("转账结果: " + result);
            assertNotNull(result);
            assertTrue(result.contains("Transaction successfully submitted"));

        } catch (Exception e) {
            System.err.println("转账测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("转账测试失败: " + e.getMessage());
        }
    }

    @Test
    public void testTokenWorkflow() {
        try {
            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("测试代币完整工作流");
            System.out.println(StringUtils.repeat("=", 60));

            System.out.println("\n步骤1: 初始化代币");
            String initResult = fabricService.invokeTokenChaincode("InitToken");
            System.out.println("代币初始化结果: " + initResult);

            System.out.println("等待交易确认...");
            Thread.sleep(3000);

            System.out.println("\n步骤2: 查询base token信息");
            String tokenInfo = fabricService.queryTokenChaincode("GetToken", "base token");
            System.out.println("base token信息: " + tokenInfo);

            System.out.println("\n步骤3: 查询总供应量");
            String supply = fabricService.queryTokenChaincode("GetTotalSupplyByType", "base token");
            System.out.println("总供应量: " + supply);

            System.out.println("\n步骤4: 创建测试用户");
            String testUser = "test_workflow_" + System.currentTimeMillis();
            String createResult = fabricService.invokeTokenChaincode("CreateUserAccount",
                testUser, "testpass", "user");
            System.out.println("创建用户结果: " + createResult);

            System.out.println("等待交易确认...");
            Thread.sleep(3000);

            System.out.println("\n步骤5: 查询用户余额");
            String balance = fabricService.queryTokenChaincode("GetUserBalance",
                testUser, "base token");
            System.out.println("用户余额: " + balance);

            System.out.println("\n步骤6: 查询用户所有代币余额");
            String allBalances = fabricService.queryTokenChaincode("GetAllUserBalances", testUser);
            System.out.println("用户所有余额: " + allBalances);

            System.out.println("\n" + StringUtils.repeat("=", 60));
            System.out.println("代币工作流测试完成!");
            System.out.println(StringUtils.repeat("=", 60) + "\n");

        } catch (Exception e) {
            System.err.println("代币工作流测试失败: " + e.getMessage());
            e.printStackTrace();
            fail("代币工作流测试失败: " + e.getMessage());
        }
    }
}
