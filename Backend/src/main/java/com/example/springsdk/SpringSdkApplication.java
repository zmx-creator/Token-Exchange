package com.example.springsdk;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class SpringSdkApplication {

    public static void main(String[] args) {
        SpringApplication.run(SpringSdkApplication.class, args);
        System.out.println("=== Hyperledger Fabric Java SDK 应用启动成功 ===");
        System.out.println("应用地址: http://localhost:8080");
        System.out.println("API文档: http://localhost:8080/api/fabric/info");
        System.out.println("================================================");
    }
} 