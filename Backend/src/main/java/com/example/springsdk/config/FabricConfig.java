package com.example.springsdk.config;

import org.hyperledger.fabric.sdk.*;
import org.hyperledger.fabric.sdk.security.CryptoSuite;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

import java.io.File;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.security.PrivateKey;
import java.util.Properties;

@Configuration
public class FabricConfig {

// IP addresses
    private static final String VM_IP = "localhost";

// orderer nodes
    private static final String ORDERER0_URL = "grpc://" + VM_IP + ":6050";
    private static final String ORDERER1_URL = "grpc://" + VM_IP + ":6051";
    private static final String ORDERER2_URL = "grpc://" + VM_IP + ":6052";
    private static final String ORDERER3_URL = "grpc://" + VM_IP + ":6053";
    private static final String ORDERER4_URL = "grpc://" + VM_IP + ":6054";
    private static final String ORDERER5_URL = "grpc://" + VM_IP + ":6055";

// peer nodes
    private static final String PEER0_EXCHANGE_URL = "grpc://" + VM_IP + ":7051";
    private static final String PEER1_EXCHANGE_URL = "grpc://" + VM_IP + ":7053";
    private static final String PEER0_LP_URL = "grpc://" + VM_IP + ":7055";
    private static final String PEER1_LP_URL = "grpc://" + VM_IP + ":7057";

// organization configuration
    private static final String MSP_ID_EXCHANGE = "ExchangeMSP";
    private static final String MSP_ID_LP = "LPMSP";

// channel and chaincode configuration
    private static final String CHANNEL_NAME = "mychannel";

// TokenManage chaincode configuration
    private static final String TOKEN_CHAINCODE_NAME = "TokenManage";
    private static final String TOKEN_CHAINCODE_VERSION = "1.0";

// LiquidityPool chaincode configuration
    private static final String LIQUIDITY_CHAINCODE_NAME = "LiquidityPool";
    private static final String LIQUIDITY_CHAINCODE_VERSION = "1.0";

// certificate paths
    private static final String CRYPTO_CONFIG_PATH = "src/main/resources/crypto-config";
    private static final String ADMIN_EXCHANGE_CERT_PATH = CRYPTO_CONFIG_PATH + "/peerOrganizations/exchange.example.com/users/Admin@exchange.example.com/msp/signcerts/Admin@exchange.example.com-cert.pem";
    private static final String ADMIN_EXCHANGE_KEY_DIR = CRYPTO_CONFIG_PATH + "/peerOrganizations/exchange.example.com/users/Admin@exchange.example.com/msp/keystore/";

    static {
        System.out.println("=== Loading FabricConfig class ===");
        System.out.println("VM_IP: " + VM_IP);
        System.out.println("MSP_ID: " + MSP_ID_EXCHANGE);
        System.out.println("CHANNEL_NAME: " + CHANNEL_NAME);
        System.out.println("TOKEN_CHAINCODE: " + TOKEN_CHAINCODE_NAME + ":" + TOKEN_CHAINCODE_VERSION);
        System.out.println("LIQUIDITY_CHAINCODE: " + LIQUIDITY_CHAINCODE_NAME + ":" + LIQUIDITY_CHAINCODE_VERSION);
        System.out.println("ADMIN_CERT_PATH: " + ADMIN_EXCHANGE_CERT_PATH);
        System.out.println("ADMIN_KEY_DIR: " + ADMIN_EXCHANGE_KEY_DIR);
    }

    @Bean
    public HFClient hfClient() throws Exception {
        System.out.println("=== Creating HFClient ===");
        HFClient client = HFClient.createNewInstance();
        client.setCryptoSuite(CryptoSuite.Factory.getCryptoSuite());
        client.setUserContext(adminUser());
        System.out.println("HFClient created successfully");
        return client;
    }

    @Bean
    public FabricUser adminUser() throws Exception {
        try {
            System.out.println("=== Loading Admin user ===");
            System.out.println("Certificate Path: " + ADMIN_EXCHANGE_CERT_PATH);
            System.out.println("Private Key Directory: " + ADMIN_EXCHANGE_KEY_DIR);

// check that the certificate files exist
            File certFile = new File(ADMIN_EXCHANGE_CERT_PATH);
            if (!certFile.exists()) {
                throw new RuntimeException("Certificate does not exist: " + ADMIN_EXCHANGE_CERT_PATH);
            }

// read the certificate
            String cert = new String(Files.readAllBytes(Paths.get(ADMIN_EXCHANGE_CERT_PATH)), "UTF-8");

// read the private key
            File keyDir = new File(ADMIN_EXCHANGE_KEY_DIR);
            if (!keyDir.exists()) {
                throw new RuntimeException("Failed to find private key directory: " + ADMIN_EXCHANGE_KEY_DIR);
            }

            File[] keyFiles = keyDir.listFiles((dir, name) -> name.endsWith("_sk"));
            if (keyFiles == null || keyFiles.length == 0) {
                throw new RuntimeException("Failed to find private key file");
            }

            String keyPem = new String(Files.readAllBytes(keyFiles[0].toPath()), "UTF-8");
            PrivateKey privateKey = FabricUser.getPrivateKeyFromString(keyPem);

            FabricUser user = new FabricUser("Admin@exchange.example.com", MSP_ID_EXCHANGE, cert, privateKey);
            System.out.println("Successfully load Admin user: " + user.getName() + ", MSP: " + user.getMspId());
            return user;
        } catch (Exception e) {
            System.err.println("Failed to load Admin user: " + e.getMessage());
            e.printStackTrace();
            throw e;
        }
    }

    @Bean
    public Channel channel(HFClient client) throws Exception {
        try {
            System.out.println("=== Creating Channel ===");

// create the peer
            Peer peer0_exchange = client.newPeer("peer0.exchange.example.com", PEER0_EXCHANGE_URL);
            Peer peer1_exchange = client.newPeer("peer1.exchange.example.com", PEER1_EXCHANGE_URL);
            Peer peer0_lp = client.newPeer("peer0.lp.example.com", PEER0_LP_URL);
            Peer peer1_lp = client.newPeer("peer1.lp.example.com", PEER1_LP_URL);

            System.out.println("Successfully created Peer nodes");

// create the orderer
            Orderer orderer0 = client.newOrderer("orderer0.example.com", ORDERER0_URL);
            Orderer orderer1 = client.newOrderer("orderer1.example.com", ORDERER1_URL);
            Orderer orderer2 = client.newOrderer("orderer2.example.com", ORDERER2_URL);
            Orderer orderer3 = client.newOrderer("orderer3.example.com", ORDERER3_URL);
            Orderer orderer4 = client.newOrderer("orderer4.example.com", ORDERER4_URL);
            Orderer orderer5 = client.newOrderer("orderer5.example.com", ORDERER5_URL);

            System.out.println("Successfully created Orderer nodes");

            System.out.println("Trying to connect the channel: " + CHANNEL_NAME);
            Channel channel = client.newChannel(CHANNEL_NAME);

// add every peer
            channel.addPeer(peer0_exchange);
            channel.addPeer(peer1_exchange);
            channel.addPeer(peer0_lp);
            channel.addPeer(peer1_lp);

// add every orderer
            channel.addOrderer(orderer0);
            channel.addOrderer(orderer1);
            channel.addOrderer(orderer2);
            channel.addOrderer(orderer3);
            channel.addOrderer(orderer4);
            channel.addOrderer(orderer5);

            System.out.println("Start to initialize channel...");
            channel.initialize();
            System.out.println("Successfully connected channel: " + CHANNEL_NAME);

            return channel;
        } catch (Exception e) {
            System.err.println("Failed to create channel: " + e.getMessage());
            e.printStackTrace();
            throw e;
        }
    }

// chaincode name and version accessors
    public static String getTokenChaincodeName() {
        return TOKEN_CHAINCODE_NAME;
    }

    public static String getTokenChaincodeVersion() {
        return TOKEN_CHAINCODE_VERSION;
    }

    public static String getLiquidityChaincodeName() {
        return LIQUIDITY_CHAINCODE_NAME;
    }

    public static String getLiquidityChaincodeVersion() {
        return LIQUIDITY_CHAINCODE_VERSION;
    }

    public static String getChannelName() {
        return CHANNEL_NAME;
    }

    public static String getMSPIdExchange() {
        return MSP_ID_EXCHANGE;
    }

    public static String getMSPIdLP() {
        return MSP_ID_LP;
    }
}

// FabricUser implementation
class FabricUser implements User {
    private String name;
    private String mspId;
    private String cert;
    private PrivateKey privateKey;

    public FabricUser(String name, String mspId, String cert, PrivateKey privateKey) {
        this.name = name;
        this.mspId = mspId;
        this.cert = cert;
        this.privateKey = privateKey;
    }

    @Override
    public String getName() { return name; }

    @Override
    public java.util.Set<String> getRoles() { return null; }

    @Override
    public String getAccount() { return null; }

    @Override
    public String getAffiliation() { return null; }

    @Override
    public Enrollment getEnrollment() {
        return new Enrollment() {
            @Override
            public PrivateKey getKey() { return privateKey; }
            @Override
            public String getCert() { return cert; }
        };
    }

    @Override
    public String getMspId() { return mspId; }

// helper: read a private key from PEM
    public static PrivateKey getPrivateKeyFromString(String keyPem) throws Exception {
        String privateKeyPEM = keyPem.replace("-----BEGIN PRIVATE KEY-----", "")
                .replace("-----END PRIVATE KEY-----", "")
                .replaceAll("\\s", "");
        byte[] encoded = java.util.Base64.getDecoder().decode(privateKeyPEM);
        java.security.spec.PKCS8EncodedKeySpec keySpec = new java.security.spec.PKCS8EncodedKeySpec(encoded);
        java.security.KeyFactory kf = java.security.KeyFactory.getInstance("EC");
        return kf.generatePrivate(keySpec);
    }
}
